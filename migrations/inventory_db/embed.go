package inventorydb

import (
	"embed"

	"minimall-lab/internal/kit"
)

//go:embed *.sql
var FS embed.FS

func AppOptions(configPath string) kit.AppOptions {
	return kit.MySQLOptions(configPath, FS)
}
