package bid

import (
	"github.com/Aalind-S/go-auction/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) PlaceBid(c *gin.Context) {

	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		return
	}

	bidRequest := PlaceBidRequest{}
	if err := c.ShouldBindJSON(&bidRequest); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := h.service.PlaceBid(&bidRequest, userID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Bid placed successfully"})
}

func (h *Handler) GetBidsByAuctionID(c *gin.Context) {
	auctionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid auction ID"})
		return
	}

	bids, err := h.service.GetBidsByAuctionID(auctionID)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to fetch bids"})
		return
	}

	var response []BidResponse
	for _, b := range bids {
		response = append(response, BidResponse{
			ID:             b.ID,
			AuctionID:      b.AuctionID,
			BidderID:       b.BidderID,
			BidderUsername: b.Bidder.Username,
			Amount:         b.Amount,
			CreatedAt:      b.CreatedAt,
		})
	}

	if response == nil {
		response = []BidResponse{}
	}

	c.JSON(200, response)
}
