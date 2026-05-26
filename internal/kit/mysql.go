package kit

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

func OpenMySQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql open: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		if err := db.PingContext(ctx); err == nil {
			return db, nil
		}
		if ctx.Err() != nil {
			db.Close()
			return nil, fmt.Errorf("mysql ping: %w", ctx.Err())
		}
		time.Sleep(time.Second)
	}
}

func InitSchema(db *sql.DB, stmts []string) error {
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("init schema: %w", err)
		}
	}
	return nil
}

func RunMigrations(db *sql.DB, migrationFS fs.FS, dir string) error {
	goose.SetBaseFS(migrationFS)
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	if err := goose.Up(db, dir); err != nil {
		return fmt.Errorf("goose up %s: %w", dir, err)
	}
	return nil
}

var (
	UserSchema = []string{
		`CREATE TABLE IF NOT EXISTS users (
			user_id VARCHAR(64) PRIMARY KEY,
			nickname VARCHAR(128) NOT NULL
		)`,
	}

	ProductSchema = []string{
		`CREATE TABLE IF NOT EXISTS products (
			product_id VARCHAR(64) PRIMARY KEY,
			name VARCHAR(128) NOT NULL,
			price BIGINT NOT NULL
		)`,
	}

	InventorySchema = []string{
		`CREATE TABLE IF NOT EXISTS inventory (
			product_id VARCHAR(64) PRIMARY KEY,
			quantity INT NOT NULL
		)`,
	}

	OrderSchema = []string{
		`CREATE TABLE IF NOT EXISTS orders (
			order_id VARCHAR(64) PRIMARY KEY,
			user_id VARCHAR(64) NOT NULL,
			amount BIGINT NOT NULL,
			status VARCHAR(32) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS order_items (
			order_id VARCHAR(64) NOT NULL,
			product_id VARCHAR(64) NOT NULL,
			quantity INT NOT NULL,
			price BIGINT NOT NULL,
			PRIMARY KEY (order_id, product_id)
		)`,
		`CREATE TABLE IF NOT EXISTS outbox_events (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			subject VARCHAR(128) NOT NULL,
			event_type VARCHAR(128) NOT NULL,
			payload JSON NOT NULL,
			published TINYINT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			published_at TIMESTAMP NULL
		)`,
	}

	PaymentSchema = []string{
		`CREATE TABLE IF NOT EXISTS payments (
			payment_id VARCHAR(64) PRIMARY KEY,
			order_id VARCHAR(64) NOT NULL UNIQUE,
			amount BIGINT NOT NULL,
			status VARCHAR(32) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS outbox_events (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			subject VARCHAR(128) NOT NULL,
			event_type VARCHAR(128) NOT NULL,
			payload JSON NOT NULL,
			published TINYINT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			published_at TIMESTAMP NULL
		)`,
	}

	ReadSchema = []string{
		`CREATE TABLE IF NOT EXISTS order_read_model (
			order_id VARCHAR(64) PRIMARY KEY,
			user_id VARCHAR(64) NOT NULL,
			amount BIGINT NOT NULL,
			status VARCHAR(32) NOT NULL,
			payment_id VARCHAR(64) NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
	}
)
