package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRateLimiter_Concurrency(t *testing.T) {
	router := setupRateLimiterRouter()

	const numWorkers = 50
	const requestsPerWorker = 20
	const targetUserID = "concurrent_user"

	var acceptedCount int32
	var rejectedCount int32

	var wg sync.WaitGroup
	wg.Add(numWorkers)

	for w := 0; w < numWorkers; w++ {
		go func() {
			defer wg.Done()
			for r := 0; r < requestsPerWorker; r++ {
				body := map[string]interface{}{
					"user_id": targetUserID,
					"payload": "data",
				}
				jsonBody, _ := json.Marshal(body)
				req, _ := http.NewRequest("POST", "/request", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				if w.Code == http.StatusOK {
					atomic.AddInt32(&acceptedCount, 1)
				} else if w.Code == http.StatusTooManyRequests {
					atomic.AddInt32(&rejectedCount, 1)
				}
			}
		}()
	}

	wg.Wait()

	if acceptedCount != 5 {
		t.Errorf("Concurrency test failed: Expected exactly 5 accepted requests, got %d", acceptedCount)
	}
	
	expectedRejections := (numWorkers * requestsPerWorker) - 5
	if rejectedCount != int32(expectedRejections) {
		t.Errorf("Concurrency test failed: Expected exactly %d rejected requests, got %d", expectedRejections, rejectedCount)
	}
}

func TestProductRepository_Concurrency(t *testing.T) {
	router := setupProductRouter()

	const numWorkers = 50
	const requestsPerWorker = 20

	var successCount int32
	var conflictCount int32

	var wg sync.WaitGroup
	wg.Add(numWorkers)

	for w := 0; w < numWorkers; w++ {
		go func() {
			defer wg.Done()
			for r := 0; r < requestsPerWorker; r++ {
				// All workers trying to create the EXACT same SKU
				body := map[string]interface{}{
					"name": "Race Product",
					"sku":  "RACE-SKU",
				}
				jsonBody, _ := json.Marshal(body)
				req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				if w.Code == http.StatusCreated {
					atomic.AddInt32(&successCount, 1)
				} else if w.Code == http.StatusConflict {
					atomic.AddInt32(&conflictCount, 1)
				}
			}
		}()
	}

	wg.Wait()

	// Even with massive concurrency, only ONE should succeed
	if successCount != 1 {
		t.Errorf("Expected exactly 1 product creation, got %d", successCount)
	}

	expectedConflicts := (numWorkers * requestsPerWorker) - 1
	if conflictCount != int32(expectedConflicts) {
		t.Errorf("Expected exactly %d conflicts, got %d", expectedConflicts, conflictCount)
	}
}
