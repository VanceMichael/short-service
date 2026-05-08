package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"short-service/internal/cache"
	"short-service/internal/config"
	"short-service/internal/model"
	"short-service/internal/repository"
	"short-service/internal/shortener"
)

type ShortURLService interface {
	CreateShortURL(ctx context.Context, originalURL, userID string, maxClicks *int64, expiresAt *time.Time) (*model.ShortURL, error)
	Redirect(ctx context.Context, shortCode string) (string, error)
	GetStats(ctx context.Context, shortCode string) (*model.ShortURL, error)
	UpdateLimits(ctx context.Context, shortCode, userID string, maxClicks *int64, expiresAt *time.Time) error
	DeleteByUserID(ctx context.Context, userID string) (int64, error)
	StartClickSync(ctx context.Context)
}

type shortURLService struct {
	repo       repository.ShortURLRepository
	redis      *cache.RedisClient
	generator  shortener.Generator
	syncInterval time.Duration
}

func NewShortURLService(
	repo repository.ShortURLRepository,
	redis *cache.RedisClient,
	cfg *config.Config,
) (ShortURLService, error) {
	var gen shortener.Generator
	var err error

	switch cfg.GeneratorType {
	case "snowflake":
		gen, err = shortener.NewSnowflakeGenerator(cfg.WorkerID)
		if err != nil {
			return nil, fmt.Errorf("failed to create snowflake generator: %w", err)
		}
	case "base62":
		fallthrough
	default:
		baseGen := shortener.NewBase62Generator(cfg.ShortCodeLength)
		gen = baseGen
	}

	return &shortURLService{
		repo:         repo,
		redis:        redis,
		generator:    gen,
		syncInterval: cfg.ClickSyncInterval,
	}, nil
}

func (s *shortURLService) CreateShortURL(ctx context.Context, originalURL, userID string, maxClicks *int64, expiresAt *time.Time) (*model.ShortURL, error) {
	if originalURL == "" || userID == "" {
		return nil, errors.New("original URL and user ID are required")
	}

	if maxClicks != nil && *maxClicks <= 0 {
		return nil, errors.New("max clicks must be positive")
	}

	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return nil, errors.New("expiration time must be in the future")
	}

	existing, err := s.repo.GetByUserAndURL(ctx, userID, originalURL)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	var shortCode string
	for i := 0; i < 5; i++ {
		input := fmt.Sprintf("%s:%s:%d", userID, originalURL, time.Now().UnixNano())
		shortCode, err = s.generator.Generate(input)
		if err != nil {
			return nil, err
		}

		existingByCode, err := s.repo.GetByShortCode(ctx, shortCode)
		if err != nil {
			return nil, err
		}
		if existingByCode == nil {
			break
		}
		if i == 4 {
			return nil, errors.New("failed to generate unique short code")
		}
	}

	shortURL, err := s.repo.Create(ctx, shortCode, originalURL, userID, maxClicks, expiresAt)
	if err != nil {
		return nil, err
	}

	return shortURL, nil
}

func (s *shortURLService) Redirect(ctx context.Context, shortCode string) (string, error) {
	if shortCode == "" {
		return "", errors.New("short code is required")
	}

	shortURL, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}
	if shortURL == nil {
		return "", errors.New("short URL not found")
	}

	if !shortURL.IsValid() {
		return "", errors.New("short URL has expired or reached click limit")
	}

	currentClicks, err := s.redis.IncrementClick(ctx, shortCode)
	if err != nil {
		log.Printf("Failed to increment click in Redis: %v", err)
	}

	if shortURL.MaxClicks != nil && currentClicks > *shortURL.MaxClicks {
		return "", errors.New("short URL has reached click limit")
	}

	return shortURL.OriginalURL, nil
}

func (s *shortURLService) GetStats(ctx context.Context, shortCode string) (*model.ShortURL, error) {
	if shortCode == "" {
		return nil, errors.New("short code is required")
	}

	shortURL, err := s.repo.GetStats(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	if shortURL == nil {
		return nil, errors.New("short URL not found")
	}

	redisClicks, err := s.redis.GetClickCount(ctx, shortCode)
	if err != nil {
		log.Printf("Failed to get clicks from Redis: %v", err)
	}

	totalClicks := shortURL.Clicks + redisClicks

	return &model.ShortURL{
		ID:          shortURL.ID,
		ShortCode:   shortURL.ShortCode,
		OriginalURL: shortURL.OriginalURL,
		UserID:      shortURL.UserID,
		Clicks:      totalClicks,
		MaxClicks:   shortURL.MaxClicks,
		ExpiresAt:   shortURL.ExpiresAt,
		CreatedAt:   shortURL.CreatedAt,
		UpdatedAt:   shortURL.UpdatedAt,
	}, nil
}

func (s *shortURLService) UpdateLimits(ctx context.Context, shortCode, userID string, maxClicks *int64, expiresAt *time.Time) error {
	if shortCode == "" || userID == "" {
		return errors.New("short code and user ID are required")
	}

	if maxClicks != nil && *maxClicks <= 0 {
		return errors.New("max clicks must be positive")
	}

	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return errors.New("expiration time must be in the future")
	}

	return s.repo.UpdateLimits(ctx, shortCode, userID, maxClicks, expiresAt)
}

func (s *shortURLService) DeleteByUserID(ctx context.Context, userID string) (int64, error) {
	if userID == "" {
		return 0, errors.New("user ID is required")
	}

	return s.repo.DeleteByUserID(ctx, userID)
}

func (s *shortURLService) StartClickSync(ctx context.Context) {
	ticker := time.NewTicker(s.syncInterval)
	defer ticker.Stop()

	log.Printf("Click sync started with interval: %v", s.syncInterval)

	for {
		select {
		case <-ctx.Done():
			log.Println("Click sync stopped")
			return
		case <-ticker.C:
			s.syncClicks(ctx)
		}
	}
}

func (s *shortURLService) syncClicks(ctx context.Context) {
	clickCounts, err := s.redis.GetAllClickCounts(ctx)
	if err != nil {
		log.Printf("Failed to get click counts from Redis: %v", err)
		return
	}

	for shortCode, redisClicks := range clickCounts {
		shortURL, err := s.repo.GetByShortCode(ctx, shortCode)
		if err != nil {
			log.Printf("Failed to get short URL %s: %v", shortCode, err)
			continue
		}
		if shortURL == nil {
			if err := s.redis.DeleteClick(ctx, shortCode); err != nil {
				log.Printf("Failed to delete click for non-existent short code %s: %v", shortCode, err)
			}
			continue
		}

		totalClicks := shortURL.Clicks + redisClicks

		if err := s.repo.UpdateClicks(ctx, shortCode, totalClicks); err != nil {
			log.Printf("Failed to update clicks for %s: %v", shortCode, err)
			continue
		}

		if err := s.redis.DeleteClick(ctx, shortCode); err != nil {
			log.Printf("Failed to clear Redis clicks for %s: %v", shortCode, err)
		}
	}
}
