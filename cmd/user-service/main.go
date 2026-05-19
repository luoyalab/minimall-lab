package main

import (
	"log"
	"net/http"
	"strings"

	"minimall-lab/internal/kit"
)

func main() {
	const service = "user-service"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://user-service:8080")
	registry := kit.Env("REGISTRY_URL", "http://registry-service:8080")
	mysqlDSN := kit.Env("MYSQL_DSN", "root:minimall@tcp(mysql:3306)/minimall?parseTime=true")
	metrics := kit.NewMetrics(service)
	mux := http.NewServeMux()
	db, err := kit.OpenMySQL(mysqlDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()
	if err := kit.InitMySQLSchema(db); err != nil {
		log.Fatalf("init schema: %v", err)
	}

	if err := kit.NewDiscovery(registry).Register(service, publicURL); err != nil {
		log.Printf("registry unavailable at startup: %v", err)
	}

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var user kit.User
		if err := kit.DecodeJSON(r, &user); err != nil {
			kit.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if user.UserID == "" || user.Nickname == "" {
			kit.WriteError(w, http.StatusBadRequest, "userID and nickname are required")
			return
		}
		_, err := db.Exec(`INSERT INTO users(user_id, nickname) VALUES(?, ?)
			ON DUPLICATE KEY UPDATE nickname = VALUES(nickname)`, user.UserID, user.Nickname)
		if err != nil {
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		metrics.Inc("minimall_users_created_total")
		kit.WriteJSON(w, http.StatusCreated, user)
	})

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/users/")
		var user kit.User
		err := db.QueryRow(`SELECT user_id, nickname FROM users WHERE user_id = ?`, id).Scan(&user.UserID, &user.Nickname)
		if err != nil {
			kit.WriteError(w, http.StatusNotFound, "user not found")
			return
		}
		kit.WriteJSON(w, http.StatusOK, user)
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}
