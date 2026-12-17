package bid

import (
	"errors"
	"time"

	"github.com/Aalind-S/go-auction/internal/auction"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	PlaceBid(req *PlaceBidRequest, userID uuid.UUID) error
}

type GormRepository struct {
	// Add your database connection or ORM instance here
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

func (r *GormRepository) PlaceBid(req *PlaceBidRequest, userID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		auctionObj := &auction.Auction{}

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(auctionObj, "id = ? AND deleted_at IS NULL", req.AuctionID).
			Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New(auction.AuctionNotFoundError)
			}
			return err
		}

		if auctionObj.SellerID == userID {
			return errors.New(auction.ErrBidderIsSeller)
		}
		if auctionObj.Status != auction.AuctionStatusActive ||
			time.Now().Before(auctionObj.StartsAt) || time.Now().After(auctionObj.EndsAt) {
			return errors.New(auction.AuctionNotActiveError)
		}
		minimumBid := auctionObj.CurrentBid
		if auctionObj.StartingBid > minimumBid {
			minimumBid = auctionObj.StartingBid
		}
		if req.Amount <= minimumBid {
			return errors.New(ErrBidAmountTooLow)
		}

		if err := tx.
			Clauses(clause.OnConflict{DoNothing: true}).
			Create(&auction.AuctionParticipant{
				AuctionID: req.AuctionID,
				UserID:    userID,
			}).Error; err != nil {
			return err
		}

		if err := tx.Create(&Bid{
			AuctionID: req.AuctionID,
			BidderID:  userID,
			Amount:    req.Amount,
		}).Error; err != nil {
			return err
		}

		return tx.Model(auctionObj).Update("current_bid", req.Amount).Error
	})
}
