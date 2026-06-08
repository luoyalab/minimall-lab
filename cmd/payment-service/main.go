package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/payment"
	paymentdb "minimall-lab/migrations/payment_db"
)

func main() {
	kit.Run(paymentdb.AppOptions("configs/payment-service.yml"), payment.Run)
}
