package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/product"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/product-service.yml"), product.Run)
}
