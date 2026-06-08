package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/notification"
)

func main() {
	kit.Run(kit.AppOptions{ConfigPath: "configs/notification-service.yml"}, notification.Run)
}
