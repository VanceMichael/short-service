package model

import (
	"testing"
	"time"
)

func TestShortURL_IsExpired(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		expiresAt *time.Time
		want      bool
	}{
		{"no expiration", nil, false},
		{"expired", func() *time.Time { t := now.Add(-1 * time.Hour); return &t }(), true},
		{"not expired", func() *time.Time { t := now.Add(1 * time.Hour); return &t }(), false},
		{"expires now", func() *time.Time { t := now.Add(-1 * time.Second); return &t }(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ShortURL{
				ExpiresAt: tt.expiresAt,
			}
			if got := s.IsExpired(); got != tt.want {
				t.Errorf("ShortURL.IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShortURL_IsClickLimitReached(t *testing.T) {
	tests := []struct {
		name      string
		clicks    int64
		maxClicks *int64
		want      bool
	}{
		{"no limit", 100, nil, false},
		{"below limit", 5, func() *int64 { i := int64(10); return &i }(), false},
		{"at limit", 10, func() *int64 { i := int64(10); return &i }(), true},
		{"above limit", 15, func() *int64 { i := int64(10); return &i }(), true},
		{"zero clicks", 0, func() *int64 { i := int64(10); return &i }(), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ShortURL{
				Clicks:    tt.clicks,
				MaxClicks: tt.maxClicks,
			}
			if got := s.IsClickLimitReached(); got != tt.want {
				t.Errorf("ShortURL.IsClickLimitReached() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShortURL_IsValid(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		clicks    int64
		maxClicks *int64
		expiresAt *time.Time
		want      bool
	}{
		{"no limits", 0, nil, nil, true},
		{"expired only", 0, nil, func() *time.Time { t := now.Add(-1 * time.Hour); return &t }(), false},
		{"click limit reached only", 10, func() *int64 { i := int64(10); return &i }(), nil, false},
		{"both expired and click limit", 10, func() *int64 { i := int64(10); return &i }(), func() *time.Time { t := now.Add(-1 * time.Hour); return &t }(), false},
		{"not expired and below limit", 5, func() *int64 { i := int64(10); return &i }(), func() *time.Time { t := now.Add(1 * time.Hour); return &t }(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ShortURL{
				Clicks:    tt.clicks,
				MaxClicks: tt.maxClicks,
				ExpiresAt: tt.expiresAt,
			}
			if got := s.IsValid(); got != tt.want {
				t.Errorf("ShortURL.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
