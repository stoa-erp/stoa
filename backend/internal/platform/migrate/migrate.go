// Package migrate implements `stoa migrate up|status|baseline`.
//
// It connects with the admin role (STOA_MIGRATE_DATABASE_URL, owner of the schema),
// never with the runtime role. After applying migrations, `up` also creates or updates
// the runtime role (STOA_APP_DB_USER, default stoa_app) as NOSUPERUSER NOBYPASSRLS and
// re-applies its grants, so RLS stays enforced for the Go server.
package migrate

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/lock"

	"github.com/stoa-erp/stoa/migrations"
)

// Env is what the migrate command reads from the environment.
type Env struct {
	DatabaseURL string // STOA_MIGRATE_DATABASE_URL (admin role)
	AppUser     string // STOA_APP_DB_USER
	AppPassword string // STOA_APP_DB_PASSWORD
}

// Tables the runtime role may read and insert but never update or delete.
// The triggers in 00001 block those writes too; the missing grants are a second wall.
var appendOnlyTables = []string{"stock_moves", "audit_logs"}

// Functions the runtime role calls directly. Everything else is reached through
// triggers, which need no EXECUTE grant.
const appFunctions = `stoa_current_tenant_id(), stoa_resolve_verified_host(text)`

// The tenant tables 00001 puts under forced RLS, in its last statement.
var m1TenantTables = []string{
	"tenant_domains", "companies", "branches", "warehouses", "users",
	"setup_progress", "audit_logs", "idempotency_keys",
	"accounts", "fiscal_periods", "journal_entries", "journal_lines",
	"products", "recipe_bom_items", "stock_moves", "installed_plugins",
}

var roleNameRE = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// Printable ASCII only: scramVerifier skips SASLprep, which would change anything else.
var passwordRE = regexp.MustCompile(`^[\x20-\x7e]+$`)

const usage = "usage: stoa migrate up|status|baseline"

// Main runs the migrate subcommand and returns the process exit code.
func Main(ctx context.Context, args []string, env Env, out io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(out, usage)
		return 2
	}
	if env.DatabaseURL == "" {
		fmt.Fprintln(out, "stoa migrate: STOA_MIGRATE_DATABASE_URL is required")
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	db, err := sql.Open("pgx", env.DatabaseURL)
	if err != nil {
		fmt.Fprintln(out, "stoa migrate:", err)
		return 1
	}
	defer db.Close()

	switch args[0] {
	case "up":
		err = up(ctx, db, env, out)
	case "status":
		err = status(ctx, db, out)
	case "baseline":
		err = baseline(ctx, db, out)
	default:
		fmt.Fprintln(out, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(out, "stoa migrate:", err)
		return 1
	}
	return 0
}

func newProvider(db *sql.DB) (*goose.Provider, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("goose locker: %w", err)
	}
	p, err := goose.NewProvider(database.DialectPostgres, db, migrations.FS,
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		return nil, fmt.Errorf("goose provider: %w", err)
	}
	return p, nil
}

func up(ctx context.Context, db *sql.DB, env Env, out io.Writer) error {
	if !roleNameRE.MatchString(env.AppUser) {
		return fmt.Errorf("STOA_APP_DB_USER %q is not a plain lowercase role name", env.AppUser)
	}
	if !passwordRE.MatchString(env.AppPassword) {
		return errors.New("STOA_APP_DB_PASSWORD is required and must be printable ASCII")
	}
	p, err := newProvider(db)
	if err != nil {
		return err
	}
	results, err := p.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, r := range results {
		fmt.Fprintf(out, "applied %s in %s\n", r.Source.Path, r.Duration.Round(time.Millisecond))
	}
	if len(results) == 0 {
		fmt.Fprintln(out, "no pending migrations")
	}
	if err := ensureAppRole(ctx, db, env.AppUser, env.AppPassword); err != nil {
		return fmt.Errorf("runtime role: %w", err)
	}
	fmt.Fprintf(out, "runtime role %s: NOSUPERUSER NOBYPASSRLS, grants applied\n", env.AppUser)
	return nil
}

func status(ctx context.Context, db *sql.DB, out io.Writer) error {
	p, err := newProvider(db)
	if err != nil {
		return err
	}
	st, err := p.Status(ctx)
	if err != nil {
		return fmt.Errorf("read migration status: %w", err)
	}
	for _, s := range st {
		applied := "pending"
		if s.State == goose.StateApplied {
			applied = "applied " + s.AppliedAt.UTC().Format(time.RFC3339)
		}
		fmt.Fprintf(out, "%05d %-40s %s\n", s.Source.Version, s.Source.Path, applied)
	}
	return nil
}

// baseline marks 00001 as applied on a database whose schema was created outside goose
// (the docker initdb mount used before migrations were embedded). It refuses unless the
// last thing 00001 does, forcing RLS with a tenant_isolation policy on every tenant
// table, is in place, so it can't hide an empty or half-built database.
func baseline(ctx context.Context, db *sql.DB, out io.Writer) error {
	var ok int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace AND n.nspname = 'public'
		WHERE c.relname = ANY($1) AND c.relkind = 'r'
		  AND c.relrowsecurity AND c.relforcerowsecurity
		  AND EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid AND p.polname = 'tenant_isolation')`,
		m1TenantTables,
	).Scan(&ok); err != nil {
		return fmt.Errorf("check 00001 schema: %w", err)
	}
	if ok != len(m1TenantTables) {
		return fmt.Errorf("00001 schema incomplete (%d of %d tenant tables have forced RLS and a policy); "+
			"on an empty database run `stoa migrate up` instead", ok, len(m1TenantTables))
	}
	p, err := newProvider(db)
	if err != nil {
		return err
	}
	// Creates goose_db_version (with version 0) when it is missing.
	if _, err := p.GetDBVersion(ctx); err != nil {
		return fmt.Errorf("prepare goose_db_version: %w", err)
	}
	store, err := database.NewStore(database.DialectPostgres, goose.DefaultTablename)
	if err != nil {
		return err
	}
	_, err = store.GetMigration(ctx, db, 1)
	switch {
	case err == nil:
		fmt.Fprintln(out, "00001 already recorded as applied; nothing to do")
		return nil
	case !errors.Is(err, database.ErrVersionNotFound):
		return fmt.Errorf("read version 1: %w", err)
	}
	if err := store.Insert(ctx, db, database.InsertRequest{Version: 1}); err != nil {
		return fmt.Errorf("record version 1: %w", err)
	}
	fmt.Fprintln(out, "recorded 00001 as applied (schema already present)")
	return nil
}

// ensureAppRole creates or updates the runtime role and re-applies its grants.
// Identifiers and the password are quoted by PostgreSQL's format(%I, %L), never by Go.
func ensureAppRole(ctx context.Context, db *sql.DB, role, password string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	var roleExists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, role).Scan(&roleExists); err != nil {
		return err
	}
	verb := "ALTER"
	if !roleExists {
		verb = "CREATE"
	} else if err := checkExistingRole(ctx, tx, role); err != nil {
		return err
	}
	verifier, err := scramVerifier(password)
	if err != nil {
		return err
	}
	stmts := []formatted{
		// Postgres stores a SCRAM verifier as given, so the plaintext never reaches the
		// server and can't end up in its statement or error logs.
		{verb + ` ROLE %I LOGIN PASSWORD %L NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION`, []string{role, verifier}},
		{`REVOKE CREATE ON SCHEMA public FROM %I`, []string{role}},
		{`GRANT USAGE ON SCHEMA public TO %I`, []string{role}},
		{`GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %I`, []string{role}},
		{`REVOKE TRUNCATE ON ALL TABLES IN SCHEMA public FROM %I`, []string{role}},
		{`GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO %I`, []string{role}},
		{`REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA public FROM %I`, []string{role}},
		{`GRANT EXECUTE ON FUNCTION ` + appFunctions + ` TO %I`, []string{role}},
		{`REVOKE ALL ON TABLE %I FROM %I`, []string{goose.DefaultTablename, role}},
		{`REVOKE ALL ON SEQUENCE %I FROM %I`, []string{goose.DefaultTablename + "_id_seq", role}},
	}
	for _, t := range appendOnlyTables {
		stmts = append(stmts, formatted{`REVOKE UPDATE, DELETE, TRUNCATE ON TABLE %I FROM %I`, []string{t, role}})
	}
	for _, s := range stmts {
		if err := s.exec(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// checkExistingRole refuses to adopt a role that could get around RLS through
// something ALTER ROLE does not reset: being the migrating role itself, membership in
// another role (SET ROLE), owning objects (an owner can turn RLS off), or a SET grant
// on a superuser-only parameter (session_replication_role skips the ledger triggers).
func checkExistingRole(ctx context.Context, tx *sql.Tx, role string) error {
	var isSelf, isMember, ownsObjects bool
	err := tx.QueryRowContext(ctx, `
		SELECT r.rolname = current_user,
		       EXISTS (SELECT 1 FROM pg_auth_members m WHERE m.member = r.oid),
		       EXISTS (SELECT 1 FROM pg_class c WHERE c.relowner = r.oid)
		    OR EXISTS (SELECT 1 FROM pg_proc p WHERE p.proowner = r.oid)
		    OR EXISTS (SELECT 1 FROM pg_namespace s WHERE s.nspowner = r.oid)
		    OR EXISTS (SELECT 1 FROM pg_type t WHERE t.typowner = r.oid)
		    OR EXISTS (SELECT 1 FROM pg_database d WHERE d.datdba = r.oid)
		    OR EXISTS (SELECT 1 FROM pg_parameter_acl a, aclexplode(a.paracl) x WHERE x.grantee = r.oid)
		FROM pg_roles r WHERE r.rolname = $1`, role).Scan(&isSelf, &isMember, &ownsObjects)
	if err != nil {
		return fmt.Errorf("inspect existing role: %w", err)
	}
	switch {
	case isSelf:
		return errors.New("STOA_APP_DB_USER must differ from the migrating (admin) role")
	case isMember:
		return fmt.Errorf("role %s is a member of another role; revoke that membership first", role)
	case ownsObjects:
		return fmt.Errorf("role %s owns database objects or has parameter grants; reassign or revoke them first", role)
	}
	return nil
}

// scramVerifier returns the SCRAM-SHA-256 verifier PostgreSQL would store for password
// (RFC 5802 / RFC 7677, same format and iteration count as libpq). It skips SASLprep,
// which only changes passwords with non-ASCII or control characters.
func scramVerifier(password string) (string, error) {
	const iterations = 4096
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	salted, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return "", err
	}
	mac := func(key []byte, msg string) []byte {
		h := hmac.New(sha256.New, key)
		h.Write([]byte(msg))
		return h.Sum(nil)
	}
	storedKey := sha256.Sum256(mac(salted, "Client Key"))
	serverKey := mac(salted, "Server Key")
	b64 := base64.StdEncoding.EncodeToString
	return fmt.Sprintf("SCRAM-SHA-256$%d:%s$%s:%s", iterations, b64(salt), b64(storedKey[:]), b64(serverKey)), nil
}

// formatted is a statement template whose %I / %L slots PostgreSQL fills in.
type formatted struct {
	tmpl string
	args []string
}

func (f formatted) exec(ctx context.Context, tx *sql.Tx) error {
	query := "SELECT format($1::text"
	values := []any{f.tmpl}
	for i, a := range f.args {
		query += fmt.Sprintf(", $%d::text", i+2)
		values = append(values, a)
	}
	var stmt string
	if err := tx.QueryRowContext(ctx, query+")", values...).Scan(&stmt); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, stmt); err != nil {
		// The statement can carry the password; report the template, not the statement.
		return fmt.Errorf("%s: %w", f.tmpl, err)
	}
	return nil
}
