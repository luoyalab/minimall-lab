package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/rating"
	readdb "minimall-lab/migrations/read_db"
)

func main() {
	kit.Run(readdb.AppOptions("configs/rating-service.yml"), rating.Run)
}
