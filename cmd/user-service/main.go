package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/user"
)

func main() {
	kit.Run(kit.ConfigOptions("configs/user-service.yml"), user.Run)
}
