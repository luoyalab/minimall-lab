package cdc

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/go-mysql-org/go-mysql/mysql"
)

type CheckpointStore struct {
	db         *sql.DB
	streamName string
}

func NewCheckpointStore(db *sql.DB, streamName string) *CheckpointStore {
	return &CheckpointStore{db: db, streamName: streamName}
}

func (s *CheckpointStore) Load(ctx context.Context) (mysql.Position, bool, error) {
	var file string
	var pos uint32
	err := s.db.QueryRowContext(ctx, `
SELECT binlog_file, binlog_pos FROM cdc_checkpoint WHERE stream_name = ?`, s.streamName).Scan(&file, &pos)
	if err == sql.ErrNoRows {
		return mysql.Position{}, false, nil
	}
	if err != nil {
		return mysql.Position{}, false, err
	}
	return mysql.Position{Name: file, Pos: pos}, true, nil
}

func (s *CheckpointStore) Save(ctx context.Context, pos mysql.Position) error {
	if pos.Name == "" {
		return fmt.Errorf("empty binlog file name")
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO cdc_checkpoint(stream_name, binlog_file, binlog_pos) VALUES(?, ?, ?)
ON DUPLICATE KEY UPDATE binlog_file = VALUES(binlog_file), binlog_pos = VALUES(binlog_pos)`,
		s.streamName, pos.Name, pos.Pos)
	return err
}

func (s *CheckpointStore) Status(ctx context.Context) (file string, pos uint64, updatedAt sql.NullTime, err error) {
	err = s.db.QueryRowContext(ctx, `
SELECT binlog_file, binlog_pos, updated_at FROM cdc_checkpoint WHERE stream_name = ?`, s.streamName).
		Scan(&file, &pos, &updatedAt)
	return
}
