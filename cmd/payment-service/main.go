package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/payment"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/payment-service.yml"), payment.Run)
}
