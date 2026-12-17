package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Aalind-S/go-auction/internal/auction"
	"github.com/Aalind-S/go-auction/internal/auth"
	"github.com/Aalind-S/go-auction/internal/bid"
	"github.com/google/uuid"
)

const baseURL = "http://localhost:8000/api"

func postReq(t *testing.T, client *http.Client, endpoint string, body interface{}, token string, expectedStatus int) []byte {
	t.Helper()
	var jsonBody []byte
	if body != nil {
		var err error
		jsonBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
	}

	req, err := http.NewRequest("POST", baseURL+endpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d. Body: %s", expectedStatus, resp.StatusCode, string(respBody))
	}

	return respBody
}

func getReq(t *testing.T, client *http.Client, endpoint string, token string, expectedStatus int) []byte {
	t.Helper()
	req, err := http.NewRequest("GET", baseURL+endpoint, nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d. Body: %s", expectedStatus, resp.StatusCode, string(respBody))
	}

	return respBody
}

func deleteReq(t *testing.T, client *http.Client, endpoint string, token string, expectedStatus int) []byte {
	t.Helper()
	req, err := http.NewRequest("DELETE", baseURL+endpoint, nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d. Body: %s", expectedStatus, resp.StatusCode, string(respBody))
	}

	return respBody
}

func TestIntegrationFlow(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}
	randSource := rand.New(rand.NewSource(time.Now().UnixNano()))
	suffix := randSource.Intn(9000) + 1000

	sellerUsername := fmt.Sprintf("seller_%d", suffix)
	sellerEmail := fmt.Sprintf("seller_%d@example.com", suffix)
	bidderUsername := fmt.Sprintf("bidder_%d", suffix)
	bidderEmail := fmt.Sprintf("bidder_%d@example.com", suffix)
	password := "securepass123"

	var sellerToken string
	var bidderToken string
	var bidderID string
	var auctionID string

	// Step 1: Register Seller
	t.Run("RegisterSeller", func(t *testing.T) {
		req := auth.RegisterRequest{
			FirstName: "Seller",
			LastName:  "User",
			Username:  sellerUsername,
			Email:     sellerEmail,
			Password:  password,
		}
		respBytes := postReq(t, client, "/auth/register", req, "", http.StatusCreated)
		var resp auth.AuthResponse
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp.Token == "" {
			t.Fatalf("expected non-empty token")
		}
		sellerToken = resp.Token
	})

	// Step 2: Register Bidder
	t.Run("RegisterBidder", func(t *testing.T) {
		req := auth.RegisterRequest{
			FirstName: "Bidder",
			LastName:  "User",
			Username:  bidderUsername,
			Email:     bidderEmail,
			Password:  password,
		}
		respBytes := postReq(t, client, "/auth/register", req, "", http.StatusCreated)
		var resp auth.AuthResponse
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp.Token == "" {
			t.Fatalf("expected non-empty token")
		}
		bidderToken = resp.Token
	})

	// Step 3: Login Seller
	t.Run("LoginSeller", func(t *testing.T) {
		req := auth.LoginRequest{
			Email:    sellerEmail,
			Password: password,
		}
		respBytes := postReq(t, client, "/auth/login", req, "", http.StatusOK)
		var resp auth.AuthResponse
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp.Token == "" {
			t.Fatalf("expected non-empty token")
		}
	})

	// Step 4: Verify Me Profile
	t.Run("VerifyMeProfile", func(t *testing.T) {
		respBytes := getReq(t, client, "/me", bidderToken, http.StatusOK)
		var resp auth.MeResponse
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp.User.Username != bidderUsername {
			t.Fatalf("expected username %s, got %s", bidderUsername, resp.User.Username)
		}
		bidderID = resp.User.ID
	})

	// Step 5: Create Auction
	t.Run("CreateAuction", func(t *testing.T) {
		startsAtStr := time.Now().UTC().Add(2 * time.Second).Format(time.RFC3339)
		endsAtStr := time.Now().UTC().Add(1 * time.Hour).Format(time.RFC3339)

		req := auction.RegisterAuctionRequest{
			Title:       fmt.Sprintf("Rolex Submariner %d", suffix),
			Description: "Excellent condition vintage timepiece.",
			StartingBid: 5000.00,
			StartsAt:    startsAtStr,
			EndsAt:      endsAtStr,
		}
		respBytes := postReq(t, client, "/auction/create", req, sellerToken, http.StatusCreated)
		var resp auction.RegisterAuctionResponse
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp.ID.String() == "" {
			t.Fatalf("expected non-empty auction ID")
		}
		auctionID = resp.ID.String()
	})

	// Wait 3 seconds for the auction start time to be reached, so it transitions to ACTIVE status
	t.Log("Waiting 3 seconds for auction to start...")
	time.Sleep(3 * time.Second)

	// Step 6: Search Auctions
	t.Run("SearchAuctions", func(t *testing.T) {
		respBytes := getReq(t, client, "/auction/search?search="+fmt.Sprintf("Rolex+Submariner+%d", suffix), bidderToken, http.StatusOK)
		var resp struct {
			Auctions []auction.AuctionResponse `json:"auctions"`
		}
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		var found *auction.AuctionResponse
		for i := range resp.Auctions {
			if resp.Auctions[i].ID.String() == auctionID {
				found = &resp.Auctions[i]
				break
			}
		}

		if found == nil {
			t.Fatalf("auction not found in search results")
		}
		if found.Status != "ACTIVE" {
			t.Fatalf("expected status ACTIVE, got %s", found.Status)
		}
	})

	// Step 7: Join Auction
	t.Run("JoinAuction", func(t *testing.T) {
		respBytes := postReq(t, client, fmt.Sprintf("/auction/%s/join", auctionID), nil, bidderToken, http.StatusOK)
		var resp map[string]string
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp["message"] != "successfully joined auction" {
			t.Fatalf("expected success message, got %v", resp)
		}
	})

	// Step 8: Place Bid
	t.Run("PlaceValidBid", func(t *testing.T) {
		req := bid.PlaceBidRequest{
			AuctionID: uuidMustParse(auctionID),
			Amount:    5100.00,
			BidderID:  uuidMustParse(bidderID),
		}
		respBytes := postReq(t, client, fmt.Sprintf("/auction/%s/bid", auctionID), req, bidderToken, http.StatusOK)
		var resp map[string]string
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp["message"] != "Bid placed successfully" {
			t.Fatalf("expected success message, got %v", resp)
		}
	})

	// Step 9: Place Lower Bid (Should Fail)
	t.Run("PlaceLowerBidRejected", func(t *testing.T) {
		req := bid.PlaceBidRequest{
			AuctionID: uuidMustParse(auctionID),
			Amount:    5050.00,
			BidderID:  uuidMustParse(bidderID),
		}
		// Expect 400 Bad Request
		respBytes := postReq(t, client, fmt.Sprintf("/auction/%s/bid", auctionID), req, bidderToken, http.StatusBadRequest)
		var resp map[string]string
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		expectedErr := "bid amount must be greater than the current bid"
		if !strings.Contains(resp["error"], expectedErr) {
			t.Fatalf("expected error containing %q, got %q", expectedErr, resp["error"])
		}
	})

	// Step 10: Place Bid on Own Auction (Should Fail)
	t.Run("SellerBidRejected", func(t *testing.T) {
		// Get seller profile id
		respBytesMe := getReq(t, client, "/me", sellerToken, http.StatusOK)
		var respMe auth.MeResponse
		if err := json.Unmarshal(respBytesMe, &respMe); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		req := bid.PlaceBidRequest{
			AuctionID: uuidMustParse(auctionID),
			Amount:    5200.00,
			BidderID:  uuidMustParse(respMe.User.ID),
		}
		// Expect 400 Bad Request
		respBytes := postReq(t, client, fmt.Sprintf("/auction/%s/bid", auctionID), req, sellerToken, http.StatusBadRequest)
		var resp map[string]string
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		expectedErr := "Bidder cannot be the seller of the auction"
		if !strings.Contains(resp["error"], expectedErr) {
			t.Fatalf("expected error containing %q, got %q", expectedErr, resp["error"])
		}
	})

	// Step 11: Fetch Bid History
	t.Run("FetchBidHistory", func(t *testing.T) {
		respBytes := getReq(t, client, fmt.Sprintf("/auction/%s/bids", auctionID), bidderToken, http.StatusOK)
		var resp []bid.BidResponse
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if len(resp) != 1 {
			t.Fatalf("expected 1 bid in history, got %d", len(resp))
		}
		if resp[0].Amount != 5100.00 {
			t.Fatalf("expected bid amount 5100.00, got %f", resp[0].Amount)
		}
		if resp[0].BidderUsername != bidderUsername {
			t.Fatalf("expected bidder username %s, got %s", bidderUsername, resp[0].BidderUsername)
		}
	})

	// Step 12: Leave Auction
	t.Run("LeaveAuction", func(t *testing.T) {
		respBytes := deleteReq(t, client, fmt.Sprintf("/auction/%s/leave", auctionID), bidderToken, http.StatusOK)
		var resp map[string]string
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp["message"] != "successfully left auction" {
			t.Fatalf("expected success message, got %v", resp)
		}
	})
}

func uuidMustParse(s string) uuid.UUID {
	u, err := uuid.Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}
