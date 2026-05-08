package repository

import (
	"context"
	"time"

	"short-service/internal/database"
	"short-service/internal/model"

	"github.com/jackc/pgx/v5"
)

type ShortURLRepository interface {
	Create(ctx context.Context, shortCode, originalURL, userID string, maxClicks *int64, expiresAt *time.Time) (*model.ShortURL, error)
	GetByShortCode(ctx context.Context, shortCode string) (*model.ShortURL, error)
	GetByUserAndURL(ctx context.Context, userID, originalURL string) (*model.ShortURL, error)
	UpdateClicks(ctx context.Context, shortCode string, clicks int64) error
	GetStats(ctx context.Context, shortCode string) (*model.ShortURL, error)
	UpdateLimits(ctx context.Context, shortCode, userID string, maxClicks *int64, expiresAt *time.Time) error
	DeleteByUserID(ctx context.Context, userID string) (int64, error)
}

type shortURLRepository struct {
	db *database.PostgresDB
}

func NewShortURLRepository(db *database.PostgresDB) ShortURLRepository {
	return &shortURLRepository{db: db}
}

func (r *shortURLRepository) Create(ctx context.Context, shortCode, originalURL, userID string, maxClicks *int64, expiresAt *time.Time) (*model.ShortURL, error) {
	query := `
		INSERT INTO short_urls (short_code, original_url, user_id, max_clicks, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, short_code, original_url, user_id, clicks, max_clicks, expires_at, created_at, updated_at
	`

	var su model.ShortURL
	err := r.db.Pool().QueryRow(ctx, query, shortCode, originalURL, userID, maxClicks, expiresAt).Scan(
		&su.ID, &su.ShortCode, &su.OriginalURL, &su.UserID, &su.Clicks, &su.MaxClicks, &su.ExpiresAt, &su.CreatedAt, &su.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &su, nil
}

func (r *shortURLRepository) GetByShortCode(ctx context.Context, shortCode string) (*model.ShortURL, error) {
	query := `
		SELECT id, short_code, original_url, user_id, clicks, max_clicks, expires_at, created_at, updated_at
		FROM short_urls
		WHERE short_code = $1
	`

	var su model.ShortURL
	err := r.db.Pool().QueryRow(ctx, query, shortCode).Scan(
		&su.ID, &su.ShortCode, &su.OriginalURL, &su.UserID, &su.Clicks, &su.MaxClicks, &su.ExpiresAt, &su.CreatedAt, &su.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &su, nil
}

func (r *shortURLRepository) GetByUserAndURL(ctx context.Context, userID, originalURL string) (*model.ShortURL, error) {
	query := `
		SELECT id, short_code, original_url, user_id, clicks, max_clicks, expires_at, created_at, updated_at
		FROM short_urls
		WHERE user_id = $1 AND original_url = $2
	`

	var su model.ShortURL
	err := r.db.Pool().QueryRow(ctx, query, userID, originalURL).Scan(
		&su.ID, &su.ShortCode, &su.OriginalURL, &su.UserID, &su.Clicks, &su.MaxClicks, &su.ExpiresAt, &su.CreatedAt, &su.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &su, nil
}

func (r *shortURLRepository) UpdateClicks(ctx context.Context, shortCode string, clicks int64) error {
	query := `
		UPDATE short_urls
		SET clicks = $1, updated_at = CURRENT_TIMESTAMP
		WHERE short_code = $2
	`

	_, err := r.db.Pool().Exec(ctx, query, clicks, shortCode)
	return err
}

func (r *shortURLRepository) GetStats(ctx context.Context, shortCode string) (*model.ShortURL, error) {
	return r.GetByShortCode(ctx, shortCode)
}

func (r *shortURLRepository) UpdateLimits(ctx context.Context, shortCode, userID string, maxClicks *int64, expiresAt *time.Time) error {
	query := `
		UPDATE short_urls
		SET max_clicks = $1, expires_at = $2, updated_at = CURRENT_TIMESTAMP
		WHERE short_code = $3 AND user_id = $4
	`

	result, err := r.db.Pool().Exec(ctx, query, maxClicks, expiresAt, shortCode, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *shortURLRepository) DeleteByUserID(ctx context.Context, userID string) (int64, error) {
	query := `
		DELETE FROM short_urls
		WHERE user_id = $1
	`

	result, err := r.db.Pool().Exec(ctx, query, userID)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
