package migrations

import "embed"

// Files embeds ordered SQL schema migrations for idempotent startup bootstrap.
//go:embed *.sql
var Files embed.FS
