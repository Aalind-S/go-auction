# System Architecture & Flow Guide

This document provides a comprehensive overview of the **Go Auction System** architecture, domain boundaries, data models, and request execution flows.

---

## 1. Project Structure

The project follows standard Go package layout conventions:

```
golang-auction/
└── go-auction/
    ├── backend/
    │   ├── cmd/
    │   │   └── api/
    │   │       └── main.go          # Application entrypoint
    │   ├── config/                  # Environment variable configuration (.env)
    │   ├── database/                # Database connection & Golang-migrate runner
    │   ├── internal/                # Private application & business logic
    │   │   ├── app/                 # Gin HTTP router setup & route registration
    │   │   ├── auction/             # Auction domain (Models, DTOs, Handlers, Services, Repository)
    │   │   ├── auth/                # Auth domain (JWT generation, Bcrypt password hashing, Auth middleware)
    │   │   ├── bid/                 # Bid domain (Bidding service, Pessimistic locking, Bid history)
    │   │   ├── common/              # Shared models (BaseModel with UUIDs, CreatedAt, UpdatedAt, DeletedAt)
    │   │   └── user/                # User domain models
    │   ├── migrations/              # SQL migration files (.up.sql, .down.sql)
    │   └── tests/                   # E2E integration test suite
    ├── frontend/                    # HTML/CSS/JS frontend static pages
    └── docs/                        # Architecture & decision documentation
```

---

## 2. Layered Architecture Pattern

Each core domain (`auction`, `bid`, `auth`) follows a strict **3-Layer Architecture**:

```
[ HTTP Client / Frontend ]
          │
          ▼
┌──────────────────┐
│   HTTP Handler   │  (Gin Handlers: Bind JSON, parse context, format JSON HTTP responses)
└─────────┬────────┘
          │
          ▼
┌──────────────────┐
│  Service Layer   │  (Business Logic: Time validations, status rules, domain invariants)
└─────────┬────────┘
          │
          ▼
┌──────────────────┐
│ Repository Layer │  (Data Access: GORM queries, PostgreSQL transactions, row locking)
└─────────┬────────┘
          │
          ▼
┌──────────────────┐
│ PostgreSQL Database│
└──────────────────┘
```

---

## 3. Core Domain Flows

### A. Authentication Flow
1. **Registration (`POST /api/auth/register`)**:
   - Accepts name, username, email, password.
   - Hashes password using `bcrypt.GenerateFromPassword`.
   - Saves `user.User` to DB. Generates signed JWT token with `claims.UserID`.
2. **Login (`POST /api/auth/login`)**:
   - Queries DB for user by email.
   - Verifies password hash using `bcrypt.CompareHashAndPassword`.
   - Returns signed JWT token.
3. **Protected Routes Middleware (`RequireAuth()`)**:
   - Extracts `Authorization: Bearer <token>` header.
   - Parses & validates JWT signature using `jwtSecret`.
   - Queries database to confirm user exists.
   - Attaches `user` struct and `userID` (UUID) to `gin.Context` (`c.Set("userID", ...)`).

---

### B. Auction Lifecycle Flow
1. **Creation (`POST /api/auction`)**:
   - Validates `starts_at` and `ends_at` (RFC3339 format, not in past, `starts_at < ends_at`).
   - Sets `starting_bid` and initial `current_bid`.
   - Status defaults to `NOT STARTED`.
2. **Search / List (`GET /api/auctions`)**:
   - Executes dynamic query with filters: `status`, `search` (LIKE query on title/description), `date_from`, `page`, `limit`.
   - Triggers `updateStatuses()` before fetching to lazily transition stale auction statuses based on `time.Now()`.
3. **Joining/Watching (`POST /api/auction/join`)**:
   - Adds entry to `auction_participants` composite primary key table (`auction_id`, `user_id`).

---

### C. Bidding & Concurrency Flow (`POST /api/auction/:id/bid`)
When a user places a bid:
1. Handler extracts `userID` from JWT context and `auction_id` from URL path.
2. Service delegates to `bid.Repository.PlaceBid()` which executes inside a **GORM Database Transaction (`tx`)**.
3. **Row Locking (`FOR UPDATE`)**:
   - `tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(auctionObj, ...)` acquires an exclusive row lock on the auction record.
4. **Validation Rules (Atomic inside transaction)**:
   - Check if bidder is the seller (`SellerID == userID` -> Rejected).
   - Check if status is `NOT STARTED` but current time is within `StartsAt` and `EndsAt` -> Auto-promotes status to `ACTIVE`.
   - Verify auction is `ACTIVE` and current time is within `[StartsAt, EndsAt]`.
   - Verify `req.Amount > minimumBid` (where `minimumBid = max(CurrentBid, StartingBid)`).
5. **Persistence**:
   - Upserts participant record into `auction_participants` (`clause.OnConflict{DoNothing: true}`).
   - Inserts new `Bid` record.
   - Updates `auction.current_bid = req.Amount`.
6. Transaction commits, releasing the row lock.

---

## 4. Database Schema Summary

- `users`: `id` (UUID PK), `username`, `email`, `password_hash`, timestamps, soft delete (`deleted_at`).
- `auctions`: `id` (UUID PK), `title`, `description`, `seller_id` (FK -> users), `winner_id` (FK -> users), `starting_bid`, `current_bid`, `status`, `starts_at`, `ends_at`, timestamps, soft delete (`deleted_at`).
- `bids`: `id` (UUID PK), `auction_id` (FK -> auctions), `bidder_id` (FK -> users), `amount`, timestamps, soft delete (`deleted_at`).
- `auction_participants`: `auction_id` (FK), `user_id` (FK) as Composite PK, `joined_at`, `notification_enabled`.
