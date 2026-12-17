# Architectural Key Decisions & Guidelines for Future Agents

This document records the architectural decisions, trade-offs, and rules made in this codebase to ensure consistency for future maintenance and feature development.

---

## 1. Database Locking & Race Condition Management

### Decision
Pessimistic locking using **PostgreSQL `FOR UPDATE`** (`clause.Locking{Strength: "UPDATE"}`) inside a GORM database transaction for bidding operations.

### Rationale
- Auction bidding is highly prone to race conditions (e.g., two users submitting bid amount \$150 at the exact same millisecond).
- Optimistic locking (using version columns) would force frequent retries on high-concurrency auctions, harming user experience.
- By acquiring `FOR UPDATE` on the target auction row, concurrent bid transactions are serialized cleanly at the database layer.

### Rule for Future Developers/Agents
- **Never update `current_bid` outside a locked transaction.**
- All validation checks (`amount > current_bid`, `status == ACTIVE`, `now < ends_at`) MUST occur *after* acquiring the row lock inside the transaction.

---

## 2. Lazy Status Transitions vs Background Workers

### Decision
Auction status transitions (`NOT STARTED` -> `ACTIVE` -> `ENDED`) are handled **lazily** during read operations via `updateStatuses()` and inside the `PlaceBid` transaction, rather than relying solely on a cron job or background scheduler.

### Rationale
- Avoids the infrastructure complexity of running a separate worker service/cron daemon for status polling.
- Ensures read queries (`SearchAuctions`, `GetAuctionByID`) and bid operations always reflect real-time clock state (`time.Now()`).

### Rule for Future Developers/Agents
- Whenever adding new query endpoints for auctions, ensure `r.updateStatuses()` is invoked before querying, or rely on database triggers/views if refactoring in the future.

---

## 3. Layered Architecture & Separation of DTOs from Models

### Decision
Database entities (`Auction`, `Bid`, `User`) are strictly separated from HTTP Request/Response DTOs (`RegisterAuctionRequest`, `AuctionResponse`, `PlaceBidRequest`).

### Rationale
- Prevents security vulnerabilities like mass-assignment attacks (e.g., users sending extra fields in JSON).
- Prevents database implementation details (e.g., `Password_Hash`, internal foreign keys) from leaking into HTTP API responses.
- Allows field transformations (e.g., converting Go `time.Time` to RFC3339 formatted strings in JSON).

### Rule for Future Developers/Agents
- **Do not return GORM model structs directly from HTTP handlers.**
- Always map to/from DTOs defined in `dto.go` for the respective package.

---

## 4. Primary Keys & Soft Deletion

### Decision
- Primary keys use **UUID v4** generated at the database level using `gen_random_uuid()` via `common.BaseModel`.
- Soft deletion is enabled on core entities via `gorm.DeletedAt`.

### Rationale
- UUIDs eliminate sequential ID enumeration attacks and enable safe frontend ID handling without exposing database record counts.
- Soft deletion preserves audit history for financial/bidding transactions.

### Rule for Future Developers/Agents
- All soft-deleted queries MUST explicitly check `deleted_at IS NULL` or use GORM's built-in scopes (`r.db.Where("deleted_at IS NULL")`).

---

## 5. Interface-Driven Dependency Injection

### Decision
Each package defines Go interfaces for its Service (`auction.Service`, `bid.Service`) and Repository (`auction.Repository`, `bid.Repository`). Struct constructors (`NewAuctionService`, `NewGormRepository`) accept and return these interfaces.

### Rationale
- Allows seamless unit testing by mocking the repository or service layers.
- Decouples HTTP handlers from GORM/PostgreSQL specifics.

### Rule for Future Developers/Agents
- Wire dependencies via interfaces in `router.go`.
- Avoid passing concrete database instances directly into service structs.
