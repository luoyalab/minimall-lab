package main

import (
	"minimall-lab/internal/flashsale"
	"minimall-lab/internal/kit"
	flashsaledb "minimall-lab/migrations/flash_sale_db"
)

func main() {
	kit.Run(flashsaledb.AppOptions("configs/flash-sale-service.yml"), flashsale.Run)
}
