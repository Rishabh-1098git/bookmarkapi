# BookmarkAPI 🔖

A simple REST API to manage bookmarks — built in **pure Go** with no external frameworks.

> Mini Project 1 of the SDE Transition Roadmap. Built to learn Go project structure, interfaces, mutex, middleware, and HTTP handlers from scratch.

---

## What I Learned Building This

| Concept | Where Used |
|---|---|
| Structs + JSON tags | `model/bookmark.go` |
| Interfaces | `store.Store` — decouples handler from storage |
| `sync.RWMutex` | Thread-safe map access in `store/store.go` |
| `defer` pattern | Guaranteed mutex unlock — like try/finally |
| `net/http` handlers | All 5 handlers in `handler/bookmark.go` |
| Method switching | Route-level GET/POST/DELETE in `main.go` |
| Middleware pattern | Logger wraps entire mux in `middleware/logger.go` |
| Early return | Every error check returns immediately |
| Go modules | `go mod init bookmarkapi` |

---

## Project Structure

```
bookmarkapi/
├── main.go              → server setup, routing, middleware wiring
├── handler/
│   └── bookmark.go      → 5 HTTP handlers
├── model/
│   └── bookmark.go      → Bookmark struct with JSON tags
├── store/
│   └── store.go         → Store interface + in-memory implementation
└── middleware/
    └── logger.go        → request logging middleware
```

---

## Run Locally

```bash
git clone https://github.com/yourusername/bookmarkapi
cd bookmarkapi
go run main.go
# Server starts on :8080
```

Requirements: Go 1.21+

---

## API Endpoints

### Create a Bookmark
```bash
curl -X POST http://localhost:8080/bookmarks \
  -H "Content-Type: application/json" \
  -d '{"title":"Go Tutorial","url":"https://golang.org","tags":["go","backend"]}'
```
Response `201 Created`:
```json
{
  "id": "5577006791947779410",
  "title": "Go Tutorial",
  "url": "https://golang.org",
  "created_at": "2026-04-25T14:12:00Z",
  "tags": ["go", "backend"]
}
```

---

### Get All Bookmarks
```bash
curl http://localhost:8080/bookmarks
```
Response `200 OK`:
```json
[
  {
    "id": "5577006791947779410",
    "title": "Go Tutorial",
    "url": "https://golang.org",
    "created_at": "2026-04-25T14:12:00Z",
    "tags": ["go", "backend"]
  }
]
```

---

### Get Bookmark by ID
```bash
curl http://localhost:8080/bookmarks/5577006791947779410
```
Response `200 OK`:
```json
{
  "id": "5577006791947779410",
  "title": "Go Tutorial",
  "url": "https://golang.org",
  "created_at": "2026-04-25T14:12:00Z",
  "tags": ["go", "backend"]
}
```
Response `404` if not found:
```json
Not Found
```

---

### Search Bookmarks
```bash
curl "http://localhost:8080/bookmarks/search?q=go"
```
Searches across `title` and `url` fields (case-insensitive).

Response `200 OK`:
```json
[
  {
    "id": "5577006791947779410",
    "title": "Go Tutorial",
    "url": "https://golang.org",
    "created_at": "2026-04-25T14:12:00Z",
    "tags": ["go", "backend"]
  }
]
```

---

### Delete a Bookmark
```bash
curl -X DELETE http://localhost:8080/bookmarks/5577006791947779410
```
Response `200 OK` if deleted.
Response `404` if not found.

---

## Key Design Decisions

**Why no framework (Gin/Fiber)?**
Built with pure `net/http` intentionally — to understand what frameworks abstract away before using them.

**Why an interface for Store?**
`store.Store` interface decouples handlers from the storage implementation. Swapping in-memory store for PostgreSQL later requires zero changes to handler code.

**Why `sync.RWMutex` over `sync.Mutex`?**
Multiple goroutines can read simultaneously — only writes need exclusive access. `RWMutex` allows concurrent reads which is more performant than blocking all readers during reads.

---

## What's Next — PulseAPI

Mini Project 2 builds on these concepts and adds:
- PostgreSQL with raw `database/sql`
- Background goroutine with `time.Ticker`
- `context.WithTimeout` for HTTP pings
- Docker + docker-compose
- Graceful shutdown with `os.Signal`
