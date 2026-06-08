package main

import (
	"minimall-lab/internal/cdc"
	"minimall-lab/internal/kit"
	readdb "minimall-lab/migrations/read_db"
)

func main() {
	kit.Run(readdb.AppOptions("configs/cdc-sync-service.yml"), cdc.Run)
}
