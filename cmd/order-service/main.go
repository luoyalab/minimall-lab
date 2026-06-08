package main

import (
	"minimall-lab/internal/kit"
	orderwire "minimall-lab/internal/order/wire"
	orderdb "minimall-lab/migrations/order_db"
)

func main() {
	kit.Run(orderdb.AppOptions("configs/order-service.yml"), orderwire.Run)
}
