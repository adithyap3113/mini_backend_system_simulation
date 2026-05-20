package services

import (
	"fmt"
	"strings"

	"backend-assignment/internal/models"
	"backend-assignment/internal/repositories"
)

// RateLimiterService encapsulates rate limiting business logic.
type RateLimiterService struct {
	repo *repositories.RateLimiterRepository
}

// NewRateLimiterService creates a new rate limiter service.
func NewRateLimiterService(repo *repositories.RateLimiterRepository) *RateLimiterService {
	return &RateLimiterService{repo: repo}
}

// ProcessRequest validates the request and checks the rate limit.
func (s *RateLimiterService) ProcessRequest(req models.RateLimitRequest) (*models.RateLimitResponse, *models.RateLimitRejection, error) {
	// Validate user_id
	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		return nil, nil, fmt.Errorf("user_id is required and must not be empty")
	}

	// Validate payload exists (not nil / JSON null)
	if req.Payload == nil {
		return nil, nil, fmt.Errorf("payload is required")
	}

	allowed, remaining, retryAfterMs := s.repo.AllowRequest(userID)

	if allowed {
		return &models.RateLimitResponse{
			Message:           "Request accepted",
			UserID:            userID,
			Payload:           req.Payload,
			RemainingRequests: remaining,
		}, nil, nil
	}

	return nil, &models.RateLimitRejection{
		Message:      fmt.Sprintf("Rate limit exceeded. Maximum 5 requests per minute for user '%s'", userID),
		UserID:       userID,
		RetryAfterMs: retryAfterMs,
	}, nil
}

// GetStats returns the current rate limiter statistics.
func (s *RateLimiterService) GetStats() models.StatsResponse {
	return s.repo.GetStats()
}

// Stop stops the background cleanup goroutine.
func (s *RateLimiterService) Stop() {
	s.repo.Stop()
}
