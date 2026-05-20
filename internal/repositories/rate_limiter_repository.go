package repositories

import (
	"sync"
	"time"

	"backend-assignment/internal/models"
)

// RateLimiterRepository provides thread-safe sliding-window rate limiting.
// It stores per-user timestamps and counters protected by a RWMutex.
type RateLimiterRepository struct {
	mu          sync.RWMutex
	timestamps  map[string][]time.Time // user_id -> sorted accepted timestamps
	accepted    map[string]int64       // lifetime accepted count per user
	rejected    map[string]int64       // lifetime rejected count per user
	window      time.Duration
	maxRequests int
	done        chan struct{}
}

// NewRateLimiterRepository creates a new rate limiter with background cleanup.
func NewRateLimiterRepository(maxRequests int, window time.Duration) *RateLimiterRepository {
	r := &RateLimiterRepository{
		timestamps:  make(map[string][]time.Time),
		accepted:    make(map[string]int64),
		rejected:    make(map[string]int64),
		window:      window,
		maxRequests: maxRequests,
		done:        make(chan struct{}),
	}
	go r.backgroundCleanup()
	return r
}

// AllowRequest atomically checks the sliding window and records the decision.
// Returns (allowed, remainingRequests, retryAfterMs).
func (r *RateLimiterRepository) AllowRequest(userID string) (bool, int, int64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.window)

	// Lazy cleanup: remove expired timestamps for this user
	r.cleanUser(userID, cutoff)

	currentCount := len(r.timestamps[userID])

	if currentCount >= r.maxRequests {
		r.rejected[userID]++
		// Calculate retry-after from the oldest timestamp in window
		retryAfter := int64(0)
		if len(r.timestamps[userID]) > 0 {
			oldest := r.timestamps[userID][0]
			retryAfter = oldest.Add(r.window).Sub(now).Milliseconds()
			if retryAfter < 0 {
				retryAfter = 0
			}
		}
		return false, 0, retryAfter
	}

	// Accept: record timestamp
	r.timestamps[userID] = append(r.timestamps[userID], now)
	r.accepted[userID]++
	remaining := r.maxRequests - len(r.timestamps[userID])

	return true, remaining, 0
}

// GetStats returns a snapshot of all user statistics.
func (r *RateLimiterRepository) GetStats() models.StatsResponse {
	r.mu.RLock()
	defer r.mu.RUnlock()

	now := time.Now()
	cutoff := now.Add(-r.window)

	// Collect all unique user IDs
	users := make(map[string]struct{})
	for uid := range r.accepted {
		users[uid] = struct{}{}
	}
	for uid := range r.rejected {
		users[uid] = struct{}{}
	}

	var stats models.StatsResponse
	var totalAccepted, totalRejected int64

	for uid := range users {
		// Count current window timestamps (without modifying)
		windowCount := 0
		for _, ts := range r.timestamps[uid] {
			if ts.After(cutoff) {
				windowCount++
			}
		}

		accepted := r.accepted[uid]
		rejected := r.rejected[uid]
		totalAccepted += accepted
		totalRejected += rejected

		stats.Users = append(stats.Users, models.UserStats{
			UserID:             uid,
			AcceptedCount:      accepted,
			RejectedCount:      rejected,
			CurrentWindowCount: windowCount,
		})
	}

	stats.TotalAccepted = totalAccepted
	stats.TotalRejected = totalRejected

	if stats.Users == nil {
		stats.Users = []models.UserStats{}
	}

	return stats
}

// Stop shuts down the background cleanup goroutine.
func (r *RateLimiterRepository) Stop() {
	close(r.done)
}

// cleanUser removes expired timestamps for a given user. Must hold write lock.
func (r *RateLimiterRepository) cleanUser(userID string, cutoff time.Time) {
	stamps, ok := r.timestamps[userID]
	if !ok {
		return
	}

	// Find first valid index (timestamps are in order)
	idx := 0
	for idx < len(stamps) && !stamps[idx].After(cutoff) {
		idx++
	}

	if idx > 0 {
		r.timestamps[userID] = stamps[idx:]
	}
}

// backgroundCleanup periodically removes expired timestamps for all users.
func (r *RateLimiterRepository) backgroundCleanup() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.done:
			return
		case <-ticker.C:
			r.mu.Lock()
			cutoff := time.Now().Add(-r.window)
			for uid := range r.timestamps {
				r.cleanUser(uid, cutoff)
				if len(r.timestamps[uid]) == 0 {
					delete(r.timestamps, uid)
				}
			}
			r.mu.Unlock()
		}
	}
}
