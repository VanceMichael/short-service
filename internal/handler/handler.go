package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"short-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service service.ShortURLService
}

func NewHandler(svc service.ShortURLService) *Handler {
	return &Handler{service: svc}
}

type CreateShortURLRequest struct {
	OriginalURL string  `json:"original_url"`
	MaxClicks *int64  `json:"max_clicks,omitempty"`
	ExpiresAt *string `json:"expires_at,omitempty"`
}

type UpdateLimitsRequest struct {
	MaxClicks *int64  `json:"max_clicks,omitempty"`
	ExpiresAt *string `json:"expires_at,omitempty"`
}

type CreateShortURLResponse struct {
	ShortCode  string    `json:"short_code"`
	OriginalURL string   `json:"original_url"`
	CreatedAt  time.Time `json:"created_at"`
}

type StatsResponse struct {
	ShortCode  string     `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	Clicks     int64      `json:"clicks"`
	CreatedAt  time.Time  `json:"created_at"`
	MaxClicks  *int64    `json:"max_clicks,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

type DeleteResponse struct {
	DeletedCount int64 `json:"deleted_count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "X-User-ID header is required")
		return
	}

	var req CreateShortURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid expires_at format, use RFC3339")
			return
		}
		expiresAt = &t
	}

	shortURL, err := h.service.CreateShortURL(r.Context(), req.OriginalURL, userID, req.MaxClicks, expiresAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := CreateShortURLResponse{
		ShortCode:  shortURL.ShortCode,
		OriginalURL: shortURL.OriginalURL,
		CreatedAt:  shortURL.CreatedAt,
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		writeError(w, http.StatusBadRequest, "short code is required")
		return
	}

	originalURL, err := h.service.Redirect(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, errors.New("short URL not found")) {
			writeError(w, http.StatusNotFound, "short URL not found")
			return
		}
		writeError(w, http.StatusGone, err.Error())
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		writeError(w, http.StatusBadRequest, "short code is required")
		return
	}

	stats, err := h.service.GetStats(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, errors.New("short URL not found")) {
			writeError(w, http.StatusNotFound, "short URL not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := StatsResponse{
		ShortCode:  stats.ShortCode,
		OriginalURL: stats.OriginalURL,
		Clicks:     stats.Clicks,
		CreatedAt:  stats.CreatedAt,
		MaxClicks:  stats.MaxClicks,
		ExpiresAt:  stats.ExpiresAt,
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) UpdateLimits(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "X-User-ID header is required")
		return
	}

	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		writeError(w, http.StatusBadRequest, "short code is required")
		return
	}

	var req UpdateLimitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid expires_at format, use RFC3339")
			return
		}
		expiresAt = &t
	}

	if err := h.service.UpdateLimits(r.Context(), shortCode, userID, req.MaxClicks, expiresAt); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "X-User-ID header is required")
		return
	}

	count, err := h.service.DeleteByUserID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := DeleteResponse{
		DeletedCount: count,
	}

	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

func parseOptionalInt64(s string) *int64 {
	if s == "" {
		return nil
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &val
}
