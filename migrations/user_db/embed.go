package userdb

import (
	"embed"

	"minimall-lab/internal/kit"
)

// FS contains only user_db DDL (embedded into user-service binary).
//
//go:embed *.sql
var FS embed.FS

// AppOptions returns bootstrap options for user-service.
func AppOptions(configPath string) kit.AppOptions {
	return kit.MySQLOptions(configPath, FS)
}
