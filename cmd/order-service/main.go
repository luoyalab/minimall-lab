package main

import (
	"minimall-lab/internal/kit"
	orderwire "minimall-lab/internal/order/wire"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/order-service.yml"), orderwire.Run)
}
