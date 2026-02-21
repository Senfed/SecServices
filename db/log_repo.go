package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LogRepo struct {
	DB *pgxpool.Pool
}

func NewLogRepo(db *pgxpool.Pool) *LogRepo {
	return &LogRepo{DB: db}
}

func (r *LogRepo) Add(ctx context.Context, actor, action string) error {
	if actor == "" {
		actor = "unknown"
	}
	_, err := r.DB.Exec(ctx, `
		INSERT INTO audit_logs(actor, action)
		VALUES ($1, $2)
	`, actor, action)
	return err
}

func (r *LogRepo) List(ctx context.Context, limit int) ([]LogEntry, error) {
	if limit <= 0 {
		limit = 200
	}

	rows, err := r.DB.Query(ctx, `
		SELECT id, created_at, actor, action
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LogEntry
	for rows.Next() {
		var e LogEntry
		if err := rows.Scan(&e.ID, &e.CreatedAt, &e.Actor, &e.Action); err != nil {
			return nil, err
		}
		out = append(out, e)
	}

	return out, rows.Err()
}
