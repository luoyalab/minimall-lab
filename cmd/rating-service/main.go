package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/rating"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/rating-service.yml"), rating.Run)
}
