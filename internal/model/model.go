package model

import (
	"time"
)

type ShortURL struct {
	ID           int64
	ShortCode    string
	OriginalURL  string
	UserID       string
	Clicks       int64
	MaxClicks    *int64
	ExpiresAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (s *ShortURL) IsExpired() bool {
	if s.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*s.ExpiresAt)
}

func (s *ShortURL) IsClickLimitReached() bool {
	if s.MaxClicks == nil {
		return false
	}
	return s.Clicks >= *s.MaxClicks
}

func (s *ShortURL) IsValid() bool {
	return !s.IsExpired() && !s.IsClickLimitReached()
}
