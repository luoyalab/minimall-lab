package cdc

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/go-mysql-org/go-mysql/canal"

	"minimall-lab/internal/analytics"
	"minimall-lab/internal/kit"
)

type Syncer struct {
	cfg        kit.CDCConfig
	source     *sql.DB
	writer     analytics.CDCWriter
	checkpoint *CheckpointStore
	metrics    *Metrics
	logger     *slog.Logger
}

func NewSyncer(cfg kit.CDCConfig, source *sql.DB, writer analytics.CDCWriter, checkpoint *CheckpointStore, metrics *Metrics, logger *slog.Logger) *Syncer {
	if cfg.StreamName == "" {
		cfg.StreamName = "order_payment_sync"
	}
	return &Syncer{cfg: cfg, source: source, writer: writer, checkpoint: checkpoint, metrics: metrics, logger: logger}
}

func (s *Syncer) Run(ctx context.Context) error {
	pos, hasCheckpoint, err := s.checkpoint.Load(ctx)
	if err != nil {
		return err
	}
	if !hasCheckpoint {
		if err := Bootstrap(ctx, s.source, s.writer, s.logger); err != nil {
			return err
		}
		pos, err = MasterPosition(ctx, s.source)
		if err != nil {
			return err
		}
		if err := s.checkpoint.Save(ctx, pos); err != nil {
			return err
		}
		s.logger.Info("cdc bootstrap checkpoint", "file", pos.Name, "pos", pos.Pos)
	}

	cfg := canal.NewDefaultConfig()
	cfg.Addr = s.cfg.Addr
	cfg.User = s.cfg.User
	cfg.Password = s.cfg.Password
	cfg.ServerID = s.cfg.ServerID
	if cfg.ServerID == 0 {
		cfg.ServerID = 100
	}
	cfg.Flavor = "mysql"
	cfg.Dump.ExecutionPath = "false"
	cfg.ParseTime = true

	for _, t := range s.cfg.Tables {
		parts := strings.SplitN(t, ".", 2)
		if len(parts) == 2 {
			cfg.IncludeTableRegex = append(cfg.IncludeTableRegex, fmt.Sprintf("%s\\.%s", parts[0], parts[1]))
		}
	}

	c, err := canal.NewCanal(cfg)
	if err != nil {
		return fmt.Errorf("canal: %w", err)
	}

	handler := NewHandler(s.writer, s.checkpoint, s.metrics, s.logger, s.cfg.StreamName)
	c.SetEventHandler(handler)

	s.logger.Info("cdc streaming binlog", "file", pos.Name, "pos", pos.Pos, "resumed", hasCheckpoint)
	errCh := make(chan error, 1)
	go func() {
		errCh <- c.RunFrom(pos)
	}()

	select {
	case <-ctx.Done():
		c.Close()
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
