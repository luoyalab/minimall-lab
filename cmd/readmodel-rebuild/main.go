package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"minimall-lab/internal/analytics"
	"minimall-lab/internal/cdc"
	"minimall-lab/internal/kit"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := kit.LoadConfig("configs/cdc-sync-service.yml")
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}
	if cfg.MySQL.DSN == "" || cfg.CDC.SourceDSN == "" {
		logger.Error("read model rebuild requires mysql.dsn and cdc.sourceDSN")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := rebuild(ctx, cfg, logger); err != nil {
		logger.Error("read model rebuild failed", "error", err)
		os.Exit(1)
	}
	logger.Info("read model rebuild completed")
}

func rebuild(ctx context.Context, cfg kit.Config, logger *slog.Logger) error {
	readDB, err := kit.OpenMySQL(cfg.MySQL.DSN)
	if err != nil {
		return fmt.Errorf("read db: %w", err)
	}
	defer readDB.Close()

	sourceDB, err := sql.Open("mysql", cfg.CDC.SourceDSN)
	if err != nil {
		return fmt.Errorf("source db: %w", err)
	}
	defer sourceDB.Close()
	if err := sourceDB.PingContext(ctx); err != nil {
		return fmt.Errorf("source db ping: %w", err)
	}

	if err := resetReadModel(ctx, readDB); err != nil {
		return err
	}

	repo := analytics.NewMySQLRepository(readDB)
	if err := cdc.Bootstrap(ctx, sourceDB, repo, logger); err != nil {
		return err
	}

	pos, err := cdc.MasterPosition(ctx, sourceDB)
	if err != nil {
		return fmt.Errorf("master position: %w", err)
	}
	stream := cfg.CDC.StreamName
	if stream == "" {
		stream = "order_payment_sync"
	}
	if err := cdc.NewCheckpointStore(readDB, stream).Save(ctx, pos); err != nil {
		return fmt.Errorf("save checkpoint: %w", err)
	}
	logger.Info("read model checkpoint saved", "stream", stream, "file", pos.Name, "pos", pos.Pos)
	return nil
}

func resetReadModel(ctx context.Context, db *sql.DB) error {
	for _, stmt := range []string{
		"DELETE FROM order_item_read_model",
		"DELETE FROM order_read_model",
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("reset read model: %w", err)
		}
	}
	return nil
}
