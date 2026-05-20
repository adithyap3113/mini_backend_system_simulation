# Backend Engineering Assignment

A production-ready, highly optimized HTTP backend service written in Go. This repository contains the full implementation of a Thread-Safe Rate Limiter and an Optimized Product Catalog.

## 🚀 Features

### Part 1: Rate Limited API
- **Strict Sliding Window:** Guarantees max 5 requests per user per 60-second window.
- **100% Concurrency Safe:** Uses `sync.RWMutex` to prevent race conditions during parallel requests. No bypass possible under massive load.
- **Thread-safe Stats:** Accurate real-time stats for accepted/rejected requests and current window counts.
- **Background Cleanup:** Goroutine automatically reaps expired timestamps periodically to prevent memory leaks.

### Part 2: Product Catalog with Media
- **O(N) vs O(1) Memory Optimization:** Radically optimizes `GET /products` list queries. It separates lightweight Product Metadata from heavy Media Arrays in memory. Listing 1,000 products with 10 image URLs each *never* loads or serializes the 10,000 URLs, achieving massive speed gains.
- **Pagination:** Built-in fast memory-based offset/limit pagination.
- **Strict Validation:** Custom URL parsing and array-size limits (max 20 URLs per array, 2048 char length, http/https only).
- **Atomic SKU Uniqueness:** SKU checks and insertion happen within the same lock block, preventing race condition duplicates.

### Senior-Level Architecture
- **Clean Architecture:** `handlers` -> `services` -> `repositories`.
- **Global Middleware:** Request IDs (UUID), Panic Recovery, and Zap Structured Logging (captures path, latency, status, IP).
- **Standardized Envelopes:** All responses use a strict `{"success": true/false, "data": {}, "error": "...", "request_id": "..."}` JSON envelope.
- **Graceful Shutdown:** Intercepts `SIGINT`/`SIGTERM` to allow outstanding requests 5 seconds to drain before closing the server.

---

## 🛠️ Project Structure

```
backend-assignment/
├── cmd/
│   └── main.go                  # Entrypoint, Dependency Injection
├── internal/
│   ├── config/                  # Environment loader
│   ├── handlers/                # HTTP layer (Gin handlers)
│   ├── middleware/              # Logging, Recovery, RequestIDs
│   ├── models/                  # Structs (split Metadata vs Media)
│   ├── repositories/            # Thread-safe in-memory storage maps
│   ├── routes/                  # API routing setup
│   ├── services/                # Business logic
│   ├── utils/                   # Zap logger, Response formatters
│   └── validators/              # Custom URL & Array validation
├── tests/                       # Unit & High-Concurrency tests
├── Dockerfile                   # Multi-stage optimized Docker build
├── docker-compose.yml           # Local cluster definition
├── Makefile                     # Build & Test automation
└── go.mod                       # Dependencies
```

---

## 🏃 Setup & Execution

### Option A: Using Docker (Recommended)
1. Ensure Docker is running.
2. Run `make docker-up` (or `docker-compose up -d --build`).
3. The server runs at `http://localhost:8080`.
4. Stop with `make docker-down`.

### Option B: Local Go Run
1. Require Go 1.22+.
2. `make deps` to install dependencies.
3. `make run` to start the server.

### Running Tests
Execute the comprehensive test suite (includes 50-worker concurrency tests):
```bash
make test
```

---

## 📖 API Documentation & cURL Examples

### 1. Rate Limiter
**Accept Request:**
```bash
curl -X POST http://localhost:8080/request \
  -H "Content-Type: application/json" \
  -d '{"user_id": "adithya", "payload": {"foo": "bar"}}'
```
*Response when accepted (200 OK):*
```json
{
  "success": true,
  "message": "Request accepted",
  "data": {
    "message": "Request accepted",
    "user_id": "adithya",
    "payload": {
      "foo": "bar"
    },
    "remaining_requests": 4
  },
  "request_id": "5170d1ab-450e-41d3-a3d2-32de255af1ea"
}
```

*Response when rejected (429 Too Many Requests):*
```json
{
  "success": false,
  "error": "Rate limit exceeded. Maximum 5 requests per minute for user 'adithya'",
  "request_id": "19b45bba-1234-41d3-a3d2-99de255af1ea"
}
```

**Get Stats:**
```bash
curl http://localhost:8080/stats
```

### 2. Product Catalog

**Create Product:**
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "MacBook Pro",
    "sku": "MBP-M3",
    "image_urls": ["https://apple.com/1.jpg", "https://apple.com/2.jpg"],
    "video_urls": []
  }'
```

**List Products (Optimized, doesn't return full media):**
```bash
curl "http://localhost:8080/products?limit=10&offset=0"
```

**Get Full Product (Includes Media):**
```bash
curl http://localhost:8080/products/{id}
```

**Add Media:**
```bash
curl -X POST http://localhost:8080/products/{id}/media \
  -H "Content-Type: application/json" \
  -d '{
    "image_urls": ["https://apple.com/3.jpg"]
  }'
```

---

## 🧠 Design Decisions & Performance Explanations

### Concurrency
Rate limits and product storage both use `sync.RWMutex`.
- `RLock()` is used aggressively for read paths (List, Get, Count) allowing massive concurrent reads.
- `Lock()` is used strictly for mutations (Create, AddMedia, CheckLimit).
- In the RateLimiter, sliding-window cleanup is done "lazily" on write, combined with a background ticker that aggressively reaps old windows to cap map memory size.

### List vs Detail Optimization
**The Problem:** If 1,000 products have 10 media URLs each, calling `GET /products` normally requires the JSON encoder to serialize 10,000 strings into memory, drastically tanking throughput.
**The Solution:** The `ProductRepository` separates the structs into `ProductMetadata` and `ProductMedia`. 
- `GET /products` iterates ONLY over `ProductMetadata`, achieving instant `O(limit)` serialization cost regardless of total media size. 
- It stitches them back together dynamically only for `GET /products/:id`.

### Production Limitations & Future Improvements
1. **In-Memory Limits:** Maps do not scale horizontally across multiple pods.
   *Future:* Move Rate Limiter to **Redis (using LUA scripts for atomic sliding windows)** and Catalog to PostgreSQL/MongoDB.
2. **Persistence:** Server restart clears all data.
   *Future:* Add database interfaces in the `repositories` package (Clean Architecture makes this swap trivial).
3. **Pagination:** Offset/Limit pagination gets slower at extreme depths (e.g., `offset=1000000`).
   *Future:* Implement Cursor-based pagination using `created_at` or `id`.
