package models

// RateLimitRequest is the request body for POST /request.
type RateLimitRequest struct {
	UserID  string      `json:"user_id" validate:"required"`
	Payload interface{} `json:"payload"`
}

// RateLimitResponse is the response for an accepted rate-limited request.
type RateLimitResponse struct {
	Message           string      `json:"message"`
	UserID            string      `json:"user_id"`
	Payload           interface{} `json:"payload,omitempty"`
	RemainingRequests int         `json:"remaining_requests"`
}

// RateLimitRejection is the response when a request is rate-limited.
type RateLimitRejection struct {
	Message          string `json:"message"`
	UserID           string `json:"user_id"`
	RetryAfterMs     int64  `json:"retry_after_ms"`
}

// UserStats represents rate limiter statistics for a single user.
type UserStats struct {
	UserID             string `json:"user_id"`
	AcceptedCount      int64  `json:"accepted_count"`
	RejectedCount      int64  `json:"rejected_count"`
	CurrentWindowCount int    `json:"current_window_count"`
}

// StatsResponse is the response for GET /stats.
type StatsResponse struct {
	Users         []UserStats `json:"users"`
	TotalAccepted int64       `json:"total_accepted"`
	TotalRejected int64       `json:"total_rejected"`
}
