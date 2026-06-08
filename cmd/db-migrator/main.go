package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"minimall-lab/internal/kit"
	flashsaledb "minimall-lab/migrations/flash_sale_db"
	inventorydb "minimall-lab/migrations/inventory_db"
	orderdb "minimall-lab/migrations/order_db"
	paymentdb "minimall-lab/migrations/payment_db"
	productdb "minimall-lab/migrations/product_db"
	readdb "minimall-lab/migrations/read_db"
	userdb "minimall-lab/migrations/user_db"
)

type migrationTarget struct {
	Name       string
	ConfigPath string
	FS         fs.FS
}

type serviceConfig struct {
	MySQL struct {
		DSN string `yaml:"dsn"`
	} `yaml:"mysql"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	targets := []migrationTarget{
		{Name: "user_db", ConfigPath: "configs/user-service.yml", FS: userdb.FS},
		{Name: "product_db", ConfigPath: "configs/product-service.yml", FS: productdb.FS},
		{Name: "inventory_db", ConfigPath: "configs/inventory-service.yml", FS: inventorydb.FS},
		{Name: "order_db", ConfigPath: "configs/order-service.yml", FS: orderdb.FS},
		{Name: "payment_db", ConfigPath: "configs/payment-service.yml", FS: paymentdb.FS},
		{Name: "read_db", ConfigPath: "configs/analytics-service.yml", FS: readdb.FS},
		{Name: "flash_sale_db", ConfigPath: "configs/flash-sale-service.yml", FS: flashsaledb.FS},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	for _, target := range targets {
		if err := migrate(ctx, target, logger); err != nil {
			logger.Error("migration failed", "database", target.Name, "error", err)
			os.Exit(1)
		}
	}
	logger.Info("all migrations completed")
}

func migrate(ctx context.Context, target migrationTarget, logger *slog.Logger) error {
	cfg, err := readServiceConfig(target.ConfigPath)
	if err != nil {
		return err
	}
	if cfg.MySQL.DSN == "" {
		return fmt.Errorf("%s mysql.dsn is empty", target.ConfigPath)
	}

	db, err := kit.OpenMySQL(cfg.MySQL.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return err
	}
	logger.Info("running migrations", "database", target.Name, "config", target.ConfigPath)
	if err := kit.RunMigrations(db, target.FS, "."); err != nil {
		return err
	}
	logger.Info("migrations completed", "database", target.Name)
	return nil
}

func readServiceConfig(path string) (serviceConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return serviceConfig{}, err
	}
	var cfg serviceConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return serviceConfig{}, err
	}
	return cfg, nil
}
