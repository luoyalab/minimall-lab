package main

import (
	"minimall-lab/internal/analytics"
	"minimall-lab/internal/kit"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/analytics-service.yml"), analytics.Run)
}
