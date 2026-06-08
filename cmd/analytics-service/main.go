package main

import (
	"minimall-lab/internal/analytics"
	"minimall-lab/internal/kit"
	readdb "minimall-lab/migrations/read_db"
)

func main() {
	kit.Run(readdb.AppOptions("configs/analytics-service.yml"), analytics.Run)
}
