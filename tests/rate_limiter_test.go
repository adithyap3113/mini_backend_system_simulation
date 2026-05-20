package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend-assignment/internal/handlers"
	"backend-assignment/internal/repositories"
	"backend-assignment/internal/routes"
	"backend-assignment/internal/services"
	"backend-assignment/internal/utils"
	"backend-assignment/internal/validators"

	"github.com/gin-gonic/gin"
)

func setupRateLimiterRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	_ = utils.InitLogger("development")
	validators.Init()

	repo := repositories.NewRateLimiterRepository(5, 60_000_000_000) // 60s in nanoseconds
	svc := services.NewRateLimiterService(repo)
	handler := handlers.NewRateLimiterHandler(svc)
	healthHandler := handlers.NewHealthHandler()

	// Empty product handler for route setup
	productRepo := repositories.NewProductRepository()
	productSvc := services.NewProductService(productRepo)
	productHandler := handlers.NewProductHandler(productSvc)

	router := gin.New()
	routes.Setup(router, productHandler, handler, healthHandler)
	return router
}

func postRequest(router *gin.Engine, body map[string]interface{}) *httptest.ResponseRecorder {
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/request", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestRateLimiter_AcceptFirst5(t *testing.T) {
	router := setupRateLimiterRouter()

	for i := 0; i < 5; i++ {
		w := postRequest(router, map[string]interface{}{
			"user_id": "user1",
			"payload": map[string]string{"data": "test"},
		})
		if w.Code != http.StatusOK {
			t.Errorf("Request %d: expected 200, got %d", i+1, w.Code)
		}
	}
}

func TestRateLimiter_Reject6th(t *testing.T) {
	router := setupRateLimiterRouter()

	for i := 0; i < 5; i++ {
		postRequest(router, map[string]interface{}{
			"user_id": "user2",
			"payload": "data",
		})
	}

	w := postRequest(router, map[string]interface{}{
		"user_id": "user2",
		"payload": "data",
	})
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("6th request: expected 429, got %d", w.Code)
	}
}

func TestRateLimiter_DifferentUsersIndependent(t *testing.T) {
	router := setupRateLimiterRouter()

	// Fill up userA
	for i := 0; i < 5; i++ {
		postRequest(router, map[string]interface{}{
			"user_id": "userA",
			"payload": "x",
		})
	}

	// userB should still be allowed
	w := postRequest(router, map[string]interface{}{
		"user_id": "userB",
		"payload": "x",
	})
	if w.Code != http.StatusOK {
		t.Errorf("userB should be allowed, got %d", w.Code)
	}
}

func TestRateLimiter_MissingUserID(t *testing.T) {
	router := setupRateLimiterRouter()

	w := postRequest(router, map[string]interface{}{
		"payload": "data",
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for missing user_id, got %d", w.Code)
	}
}

func TestRateLimiter_MissingPayload(t *testing.T) {
	router := setupRateLimiterRouter()

	w := postRequest(router, map[string]interface{}{
		"user_id": "user1",
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for missing payload, got %d", w.Code)
	}
}

func TestRateLimiter_EmptyUserID(t *testing.T) {
	router := setupRateLimiterRouter()

	w := postRequest(router, map[string]interface{}{
		"user_id": "",
		"payload": "data",
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for empty user_id, got %d", w.Code)
	}
}

func TestRateLimiter_NullPayload(t *testing.T) {
	router := setupRateLimiterRouter()

	w := postRequest(router, map[string]interface{}{
		"user_id": "user1",
		"payload": nil,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for null payload, got %d", w.Code)
	}
}

func TestRateLimiter_Stats(t *testing.T) {
	router := setupRateLimiterRouter()

	// 5 accepted + 2 rejected for user1
	for i := 0; i < 7; i++ {
		postRequest(router, map[string]interface{}{
			"user_id": "statsuser",
			"payload": "data",
		})
	}

	req, _ := http.NewRequest("GET", "/stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Stats: expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Stats response missing data field")
	}

	totalAccepted := int(data["total_accepted"].(float64))
	totalRejected := int(data["total_rejected"].(float64))

	if totalAccepted != 5 {
		t.Errorf("Expected 5 accepted, got %d", totalAccepted)
	}
	if totalRejected != 2 {
		t.Errorf("Expected 2 rejected, got %d", totalRejected)
	}
}

func TestHealth(t *testing.T) {
	router := setupRateLimiterRouter()

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health: expected 200, got %d", w.Code)
	}
}
