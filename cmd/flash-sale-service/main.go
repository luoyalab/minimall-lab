package main

import (
	"minimall-lab/internal/flashsale"
	"minimall-lab/internal/kit"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/flash-sale-service.yml"), flashsale.Run)
}
