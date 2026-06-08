package main

import (
	"minimall-lab/internal/inventory"
	"minimall-lab/internal/kit"
	inventorydb "minimall-lab/migrations/inventory_db"
)

func main() {
	kit.Run(inventorydb.AppOptions("configs/inventory-service.yml"), inventory.Run)
}
