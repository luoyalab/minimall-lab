package main

import (
	"minimall-lab/internal/gateway"
	"minimall-lab/internal/kit"
)

func main() {
	kit.Run(kit.AppOptions{ConfigPath: "configs/api-gateway.yml"}, gateway.Run)
}
