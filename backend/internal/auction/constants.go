package auction

type AuctionStatus string

const (
	AuctionStatusNotStarted AuctionStatus = "NOT STARTED"
	AuctionStatusActive     AuctionStatus = "ACTIVE"
	AuctionStatusEnded      AuctionStatus = "ENDED"
	AuctionStatusCancelled  AuctionStatus = "CANCELLED"
)

const (
	AuctionNotFoundError        = "Auction not found"
	AuctionNotActiveError       = "Auction is not active"
	ErrBidderIsSeller           = "Bidder cannot be the seller of the auction"
	ErrUserAlreadyJoinedAuction = "User has already joined the auction"
)
