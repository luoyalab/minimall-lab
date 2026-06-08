package main

import (
	"minimall-lab/internal/cdc"
	"minimall-lab/internal/kit"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/cdc-sync-service.yml"), cdc.Run)
}
