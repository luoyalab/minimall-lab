package main

import (
	"minimall-lab/internal/inventory"
	"minimall-lab/internal/kit"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/inventory-service.yml"), inventory.Run)
}
