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

func setupProductRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	_ = utils.InitLogger("development")
	validators.Init()

	productRepo := repositories.NewProductRepository()
	productSvc := services.NewProductService(productRepo)
	productHandler := handlers.NewProductHandler(productSvc)

	// Dummy rate limiter to satisfy routes setup
	rlRepo := repositories.NewRateLimiterRepository(5, 60*1000000000)
	rlSvc := services.NewRateLimiterService(rlRepo)
	rlHandler := handlers.NewRateLimiterHandler(rlSvc)
	healthHandler := handlers.NewHealthHandler()

	router := gin.New()
	routes.Setup(router, productHandler, rlHandler, healthHandler)
	return router
}

func TestProduct_Create(t *testing.T) {
	router := setupProductRouter()

	body := map[string]interface{}{
		"name": "Test Product",
		"sku":  "SKU-123",
		"image_urls": []string{
			"http://example.com/img1.jpg",
			"https://example.com/img2.jpg",
		},
		"video_urls": []string{},
	}

	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created, got %d. Body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	data := resp["data"].(map[string]interface{})
	if data["name"] != "Test Product" {
		t.Errorf("Expected name 'Test Product', got %v", data["name"])
	}
	if data["sku"] != "SKU-123" {
		t.Errorf("Expected SKU 'SKU-123', got %v", data["sku"])
	}
	if data["image_count"].(float64) != 2 {
		t.Errorf("Expected image_count 2, got %v", data["image_count"])
	}
}

func TestProduct_CreateValidation(t *testing.T) {
	router := setupProductRouter()

	tests := []struct {
		name         string
		body         map[string]interface{}
		expectedCode int
	}{
		{
			name: "Empty Name",
			body: map[string]interface{}{
				"name": "",
				"sku":  "SKU-1",
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Empty SKU",
			body: map[string]interface{}{
				"name": "Prod 2",
				"sku":  "",
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Invalid URL scheme",
			body: map[string]interface{}{
				"name": "Prod 3",
				"sku":  "SKU-3",
				"image_urls": []string{
					"ftp://example.com/img.jpg",
				},
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Too many URLs",
			body: map[string]interface{}{
				"name":       "Prod 4",
				"sku":        "SKU-4",
				"image_urls": make([]string, 25), // Over the 20 limit (invalid URLs anyway)
			},
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tt.body)
			req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedCode {
				t.Errorf("Expected %d, got %d. Body: %s", tt.expectedCode, w.Code, w.Body.String())
			}
		})
	}
}

func TestProduct_DuplicateSKU(t *testing.T) {
	router := setupProductRouter()

	body := map[string]interface{}{
		"name": "Prod A",
		"sku":  "DUPE-SKU",
	}

	jsonBody, _ := json.Marshal(body)

	// First request should succeed
	req1, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("First request failed: %d", w1.Code)
	}

	// Second request should fail with 409 Conflict
	req2, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusConflict {
		t.Fatalf("Expected 409 Conflict for duplicate SKU, got %d", w2.Code)
	}
}

func TestProduct_ListAndGet(t *testing.T) {
	router := setupProductRouter()

	// Create a product
	body := map[string]interface{}{
		"name": "Listable Prod",
		"sku":  "LIST-1",
		"image_urls": []string{
			"http://example.com/1.jpg",
			"http://example.com/2.jpg",
		},
	}
	jsonBody, _ := json.Marshal(body)
	req1, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	var createResp map[string]interface{}
	json.Unmarshal(w1.Body.Bytes(), &createResp)
	createdData := createResp["data"].(map[string]interface{})
	id := createdData["id"].(string)

	// 1. Test List
	reqList, _ := http.NewRequest("GET", "/products?limit=10&offset=0", nil)
	wList := httptest.NewRecorder()
	router.ServeHTTP(wList, reqList)

	if wList.Code != http.StatusOK {
		t.Fatalf("List failed: %d", wList.Code)
	}

	var listResp map[string]interface{}
	json.Unmarshal(wList.Body.Bytes(), &listResp)
	listData := listResp["data"].(map[string]interface{})
	items := listData["items"].([]interface{})

	if len(items) != 1 {
		t.Fatalf("Expected 1 item, got %d", len(items))
	}

	item := items[0].(map[string]interface{})
	if _, ok := item["image_urls"]; ok {
		t.Fatal("List endpoint returned heavy media array!")
	}
	if item["thumbnail_url"] != "http://example.com/1.jpg" {
		t.Errorf("Expected thumbnail, got %v", item["thumbnail_url"])
	}

	// 2. Test Get
	reqGet, _ := http.NewRequest("GET", "/products/"+id, nil)
	wGet := httptest.NewRecorder()
	router.ServeHTTP(wGet, reqGet)

	if wGet.Code != http.StatusOK {
		t.Fatalf("Get failed: %d", wGet.Code)
	}

	var getResp map[string]interface{}
	json.Unmarshal(wGet.Body.Bytes(), &getResp)
	getData := getResp["data"].(map[string]interface{})

	if urls, ok := getData["image_urls"].([]interface{}); !ok || len(urls) != 2 {
		t.Fatal("Get endpoint did not return heavy media array!")
	}
}

func TestProduct_AddMedia(t *testing.T) {
	router := setupProductRouter()

	// Create
	body := map[string]interface{}{
		"name": "Media Prod",
		"sku":  "MED-1",
	}
	jsonBody, _ := json.Marshal(body)
	req1, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	var createResp map[string]interface{}
	json.Unmarshal(w1.Body.Bytes(), &createResp)
	id := createResp["data"].(map[string]interface{})["id"].(string)

	// Add Media
	addBody := map[string]interface{}{
		"image_urls": []string{"http://example.com/new.jpg"},
	}
	addJson, _ := json.Marshal(addBody)
	reqAdd, _ := http.NewRequest("POST", "/products/"+id+"/media", bytes.NewBuffer(addJson))
	reqAdd.Header.Set("Content-Type", "application/json")
	wAdd := httptest.NewRecorder()
	router.ServeHTTP(wAdd, reqAdd)

	if wAdd.Code != http.StatusOK {
		t.Fatalf("Add media failed: %d", wAdd.Code)
	}

	var addResp map[string]interface{}
	json.Unmarshal(wAdd.Body.Bytes(), &addResp)
	addData := addResp["data"].(map[string]interface{})

	if addData["image_count"].(float64) != 1 {
		t.Errorf("Expected 1 image, got %v", addData["image_count"])
	}
}
