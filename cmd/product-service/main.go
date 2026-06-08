package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/product"
	productdb "minimall-lab/migrations/product_db"
)

func main() {
	kit.Run(productdb.AppOptions("configs/product-service.yml"), product.Run)
}
