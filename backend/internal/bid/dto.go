package bid

import (
	"time"

	"github.com/google/uuid"
)

type PlaceBidRequest struct {
	AuctionID uuid.UUID `json:"auction_id" binding:"required"`
	Amount    float64   `json:"amount" binding:"required"`
	BidderID  uuid.UUID `json:"bidder_id" binding:"required"`
}

type BidResponse struct {
	ID             uuid.UUID `json:"id"`
	AuctionID      uuid.UUID `json:"auction_id"`
	BidderID       uuid.UUID `json:"bidder_id"`
	BidderUsername string    `json:"bidder_username"`
	Amount         float64   `json:"amount"`
	CreatedAt      time.Time `json:"created_at"`
}
