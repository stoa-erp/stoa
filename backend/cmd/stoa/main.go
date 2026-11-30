package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"github.com/stoa-erp/stoa/internal/platform/migrate"
	"github.com/stoa-erp/stoa/internal/platform/tenant"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		os.Exit(migrate.Main(context.Background(), os.Args[2:], migrate.Env{
			DatabaseURL: os.Getenv("STOA_MIGRATE_DATABASE_URL"),
			AppUser:     envOr("STOA_APP_DB_USER", "stoa_app"),
			AppPassword: os.Getenv("STOA_APP_DB_PASSWORD"),
		}, os.Stdout))
	}

	healthcheck := flag.Bool("healthcheck", false, "probe local /healthz endpoint and exit")
	flag.Parse()

	addr := envOr("STOA_HTTP_ADDR", "127.0.0.1:8080")
	if *healthcheck {
		os.Exit(runHealthcheck(addr))
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	mode := envOr("STOA_DEPLOY_MODE", "self_hosted")
	baseDomain, ok := tenant.NormalizeHost(envOr("STOA_BASE_DOMAIN", "localhost"))
	if !ok {
		logger.Error("invalid STOA_BASE_DOMAIN configuration")
		os.Exit(1)
	}

	var resolver tenant.Resolver
	switch mode {
	case "self_hosted", "dedicated_silo":
		defaultTenant := envOr("STOA_DEFAULT_TENANT_ID", "00000000-0000-0000-0000-000000000001")
		if !uuidPattern.MatchString(defaultTenant) {
			logger.Error("invalid STOA_DEFAULT_TENANT_ID: must be a UUID")
			os.Exit(1)
		}
		resolver = tenant.StaticResolver{
			TenantID:      defaultTenant,
			CanonicalHost: baseDomain,
			Mode:          mode,
		}
	case "shared_cell":
		logger.Error("shared_cell mode requires the database-backed host resolver (not wired yet; failing closed)")
		os.Exit(1)
	default:
		logger.Error("unknown STOA_DEPLOY_MODE", "mode", mode)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(logger, w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		// TODO(M1): verify PostgreSQL (non-superuser role check) and S3/RustFS connectivity.
		writeJSON(logger, w, http.StatusOK, map[string]string{"status": "ready"})
	})

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := tenant.FromContext(r.Context()); !ok {
			http.Error(w, "tenant context missing", http.StatusInternalServerError)
			return
		}
		writeJSON(logger, w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("/api/", tenant.Middleware(resolver, logger)(apiMux))

	handler := recoverMiddleware(logger, securityHeadersMiddleware(mux))
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("stoa server starting", "addr", addr, "mode", mode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("stoa server stopped cleanly")
}

func runHealthcheck(addr string) int {
	probeAddr := addr
	if len(probeAddr) > 0 && probeAddr[0] == ':' {
		probeAddr = "127.0.0.1" + probeAddr
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + probeAddr + "/healthz")
	if err != nil {
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func recoverMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered", "panic", rec, "path", r.URL.Path)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSON(logger *slog.Logger, w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		logger.Error("failed to marshal json response", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		logger.Error("failed to write json response", "error", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
