# SweetoCafe — Project Memo

## What We're Building
Real-time cafe order system:
- Customer scans QR code at table → opens menu on phone
- Customer orders → order sent instantly to kitchen screen
- Kitchen updates order status → customer notified in real-time

---

## Tech Stack
| Layer | Tech |
|---|---|
| Frontend | React + Vite |
| Backend | Go + Gin |
| Real-time | WebSockets (gorilla/websocket) |
| Database | MongoDB (driver already in go.mod) |
| Auth | JWT (future) |

---

## Current Project Structure
```
SweetoCafe/
├── backend/
│   ├── cmd/server/main.go       ← entrypoint, Gin running on :8080
│   ├── internal/
│   │   ├── handler/             ← HTTP handlers (to be created)
│   │   ├── service/             ← business logic (to be created)
│   │   ├── repository/          ← DB layer (to be created)
│   │   ├── models/              ← structs (to be created)
│   │   └── middleware/          ← auth etc (to be created)
│   ├── config/
│   ├── pkg/
│   └── go.mod                   ← module: sweetocafe
└── frontend/                    ← not started yet
```

---

## Current main.go
```go
package main

import "github.com/gin-gonic/gin"

func main() {
    r := gin.Default()

    r.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Sweeto Cafe API running!"})
    })

    r.Run(":8080")
}
```

---

## go.mod has
- `github.com/gin-gonic/gin v1.12.0`
- `go.mongodb.org/mongo-driver/v2 v2.5.0`
- Need to add: `github.com/gorilla/websocket`

---

## Data Flow
```
Customer scans QR (table 3)
  → React loads /menu?table=3
    → Customer orders
      → POST /api/orders
        → Go saves to MongoDB
          → WebSocket broadcasts to Kitchen UI ⚡
            → Kitchen clicks "Ready"
              → WebSocket broadcasts back to customer
```

---

## API Plan
```
GET  /api/tables           → list all tables
GET  /api/menu             → list menu items
POST /api/orders           → place order (customer)
GET  /api/orders           → get active orders (kitchen)
PUT  /api/orders/:id       → update order status (kitchen)
WS   /ws/kitchen           → kitchen real-time listener
WS   /ws/table/:id         → customer real-time listener
GET  /api/tables/:id/qr    → generate QR code image
```

---

## Data Models (to build)
```go
// Table
type Table struct {
    ID     string `bson:"_id"`
    Number int    `bson:"number"`
    Status string `bson:"status"` // "vacant" | "occupied"
}

// MenuItem
type MenuItem struct {
    ID          string  `bson:"_id"`
    Name        string  `bson:"name"`
    Price       float64 `bson:"price"`
    Description string  `bson:"description"`
    Category    string  `bson:"category"`
    Available   bool    `bson:"available"`
}

// Order
type Order struct {
    ID        string      `bson:"_id"`
    TableID   string      `bson:"table_id"`
    Items     []OrderItem `bson:"items"`
    Status    string      `bson:"status"` // "pending" | "preparing" | "ready" | "served"
    CreatedAt int64       `bson:"created_at"`
}

// OrderItem
type OrderItem struct {
    MenuItemID string  `bson:"menu_item_id"`
    Name       string  `bson:"name"`
    Quantity   int     `bson:"quantity"`
    Price      float64 `bson:"price"`
}
```

---

## Next Steps (in order)
1. [ ] `go get github.com/gorilla/websocket`
2. [ ] Create `internal/models/` — Table, MenuItem, Order structs
3. [ ] Create `internal/repository/` — MongoDB CRUD functions
4. [ ] Create `internal/handler/` — Gin route handlers
5. [ ] Wire routes into `main.go`
6. [ ] Add WebSocket hub (`internal/hub/hub.go`)
7. [ ] Start React frontend

---

## To Resume in New Chat
Tell Claude:
> "Read SWEETOCAFE_MEMO.md and continue building the SweetoCafe backend. Next step is Phase 1: create internal/models/ structs and internal/repository/ MongoDB layer."
