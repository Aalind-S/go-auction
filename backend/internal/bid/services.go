package bid

import (
	"errors"

	"github.com/google/uuid"
)

type Service interface {
	PlaceBid(req *PlaceBidRequest, userID uuid.UUID) error
	GetBidsByAuctionID(auctionID uuid.UUID) ([]Bid, error)
}

type BidService struct {
	repo Repository
}

func NewBidService(repo Repository) Service {
	return &BidService{repo: repo}
}

func (b *BidService) PlaceBid(req *PlaceBidRequest, userID uuid.UUID) error {
	// Validate the bid amount
	if req.Amount <= 0 {
		return errors.New(ErrInvalidBidAmount)
	}

	err := b.repo.PlaceBid(req, userID)
	if err != nil {
		return err
	}
	return nil
}

func (b *BidService) GetBidsByAuctionID(auctionID uuid.UUID) ([]Bid, error) {
	return b.repo.GetBidsByAuctionID(auctionID)
}
