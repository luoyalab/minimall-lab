package user

import (
	"context"
	"database/sql"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) Upsert(ctx context.Context, userID, nickname string) error {
	_, err := r.db.Exec(`INSERT INTO users(user_id, nickname) VALUES(?, ?) ON DUPLICATE KEY UPDATE nickname = VALUES(nickname)`, userID, nickname)
	return err
}

func (r *mysqlRepo) Get(ctx context.Context, userID string) (string, error) {
	var nickname string
	err := r.db.QueryRow(`SELECT nickname FROM users WHERE user_id = ?`, userID).Scan(&nickname)
	return nickname, err
}
