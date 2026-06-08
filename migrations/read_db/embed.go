package readdb

import (
	"embed"

	"minimall-lab/internal/kit"
)

// FS is shared by analytics-service, rating-service, and cdc-sync-service (read model only).
//
//go:embed *.sql
var FS embed.FS

func AppOptions(configPath string) kit.AppOptions {
	return kit.MySQLOptions(configPath, FS)
}
