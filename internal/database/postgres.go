package database

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresDB struct {
	pool *pgxpool.Pool
}

func NewPostgresDB(ctx context.Context, url string) (*PostgresDB, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &PostgresDB{pool: pool}, nil
}

func (db *PostgresDB) Pool() *pgxpool.Pool {
	return db.pool
}

func (db *PostgresDB) Close() {
	db.pool.Close()
}

func (db *PostgresDB) InitSchema(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS short_urls (
		id BIGSERIAL PRIMARY KEY,
		short_code VARCHAR(32) NOT NULL UNIQUE,
		original_url TEXT NOT NULL,
		user_id VARCHAR(255) NOT NULL,
		clicks BIGINT NOT NULL DEFAULT 0,
		max_clicks BIGINT,
		expires_at TIMESTAMP,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (user_id, original_url)
	);

	CREATE INDEX IF NOT EXISTS idx_short_urls_short_code ON short_urls(short_code);
	CREATE INDEX IF NOT EXISTS idx_short_urls_user_id ON short_urls(user_id);
	`

	_, err := db.pool.Exec(ctx, schema)
	return err
}
