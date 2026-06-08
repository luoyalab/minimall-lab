package main

import (
	"minimall-lab/internal/kit"
	"minimall-lab/internal/user"
	userdb "minimall-lab/migrations/user_db"
)

func main() {
	kit.Run(userdb.AppOptions("configs/user-service.yml"), user.Run)
}
