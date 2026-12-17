# Go Fundamentals & Idiomatic Concepts Used in this Codebase

This document serves as a revision cheat-sheet on the Go language fundamentals, idioms, and design patterns utilized across this project.

---

## 1. Struct Embedding & Composition

Go does not have traditional object-oriented inheritance. Instead, it uses **struct embedding** (composition).

### Example in `internal/auction/models.go`:
```go
type Auction struct {
    common.BaseModel // Anonymous embedded field
    Title       string
    Description string
    SellerID    uuid.UUID
    // ...
}
```
- `BaseModel` defines `ID`, `CreatedAt`, `UpdatedAt`, and `DeletedAt`.
- By embedding `common.BaseModel` anonymously without a field name, `Auction` inherits all fields of `BaseModel` directly (e.g., `auction.ID` or `auction.CreatedAt`).    

---

## 2. Interfaces & Implicit Implementation

In Go, interfaces are satisfied **implicitly**. A type implements an interface simply by implementing all its declared methods — no `implements` keyword is needed.

### Example in `internal/bid/services.go`:
```go
type Service interface {
    PlaceBid(req *PlaceBidRequest, userID uuid.UUID) error
    GetBidsByAuctionID(auctionID uuid.UUID) ([]Bid, error)
}

type BidService struct {
    repo Repository
}
 
func (b *BidService) PlaceBid(req *PlaceBidRequest, userID uuid.UUID) error { ... }
func (b *BidService) GetBidsByAuctionID(auctionID uuid.UUID) ([]Bid, error) { ... }
```
Because `*BidService` implements both `PlaceBid` and `GetBidsByAuctionID`, it automatically satisfies the `bid.Service` interface.

---

## 3. Pointer Receivers vs Value Receivers

Go methods can be declared with pointer receivers `(s *AuctionService)` or value receivers `(a Auction)`.

### Why Pointer Receivers `(s *AuctionService)` are used in Services/Repositories:
- **Efficiency**: Avoids copying the entire struct state when invoking methods.
- **Consistency**: Allows mutating struct fields if needed.
- **Interface Satisfaction**: If a method is defined on a pointer receiver `*BidService`, passing `&BidService{}` satisfies the interface.

---

## 4. Error Handling Patterns

Go handles errors explicitly as return values (`val, err := function()`).

### A. Sentinel Errors & Constants (`errors.New`)
In `internal/auction/constants.go`:
```go
const (
    AuctionNotFoundError = "auction not found"
    ErrBidderIsSeller    = "seller cannot bid on their own auction"
)
```
Used in repository/service logic to return structured error messages:
```go
if auctionObj.SellerID == userID {
    return errors.New(auction.ErrBidderIsSeller)
}
```

### B. Error Checking with `errors.Is`
In `internal/bid/repository.go` and `internal/auth/middleware.go`:
```go
if errors.Is(err, gorm.ErrRecordNotFound) {
    return errors.New(auction.AuctionNotFoundError)
}
```
`errors.Is` unwraps error chains to check if an error matches a target sentinel error (like `gorm.ErrRecordNotFound`).

---

## 5. Middleware & Context Value Passing in Gin

Gin uses a pipeline of handler functions. Middleware functions modify the `*gin.Context` before passing control to downstream handlers via `c.Next()`.

### Example in `internal/auth/middleware.go`:
```go
c.Set("user", currentUser)
c.Set("userID", claims.UserID)
c.Next()
```
Downstream handlers retrieve the value using context type assertions:
```go
userIDRaw, _ := c.Get("userID")
userID := userIDRaw.(uuid.UUID) // Type assertion
```

---

## 6. GORM Transactions & Row Locking Clauses

To maintain data integrity during concurrent database modifications, Go utilizes database transactions.

### Example in `internal/bid/repository.go`:
```go
return r.db.Transaction(func(tx *gorm.DB) error {
    // tx represents the active database transaction session
    if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(auctionObj, ...).Error; err != nil {
        return err // Returning an error automatically TRIGGERS A ROLLBACK
    }

    // Operations on tx...
    return nil // Returning nil TRIGGERS A COMMIT
})
```
- If the closure function returns `nil`, GORM executes `COMMIT`.
- If the closure function returns an `error`, GORM automatically executes `ROLLBACK`.

---

## 7. Struct Field Tags & Binding Annotations

Go uses backtick metadata tags on struct fields for reflection-based libraries (like Gin JSON binding & GORM ORM).

### Example in `internal/auction/dto.go` & `models.go`:
```go
type RegisterAuctionRequest struct {
    Title       string  `json:"title" binding:"required"`
    StartingBid float64 `json:"starting_bid" binding:"required,gt=0"`
    StartsAt    string  `json:"starts_at" binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
}

type Auction struct {
    SellerID uuid.UUID `gorm:"type:uuid;not null;index"`
    Status   AuctionStatus `gorm:"type:varchar(20);not null;default:'NOT STARTED'"`
}
```
- `json:"..."`: Controls JSON key naming during serialization/deserialization.
- `binding:"..."`: Evaluated by `gin.ShouldBindJSON()` for automatic HTTP request validation.
- `gorm:"..."`: Defines PostgreSQL column types, constraints, foreign keys, and indexes.
