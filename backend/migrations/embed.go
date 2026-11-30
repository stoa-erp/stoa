// Package migrations holds the forward-only goose SQL migrations, embedded into the
// stoa binary so `stoa migrate up` needs no files on the host.
package migrations

import "embed"

// FS contains every *.sql migration in this directory.
//
//go:embed *.sql
var FS embed.FS
