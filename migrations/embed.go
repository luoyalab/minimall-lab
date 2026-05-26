package migrations

import "embed"

// FS embeds every service-owned migration directory. Each RPC service passes
// only its own subdirectory to goose, so service database ownership remains
// explicit even though the binary contains all migration files.
//
//go:embed */*.sql
var FS embed.FS
