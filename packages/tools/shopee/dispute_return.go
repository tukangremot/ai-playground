package shopee

import (
	"context"
	"net/http"
)

const disputeReturnPath = "/api/v2/returns/dispute"

// DisputeReturnRequest defines the request body for Shopee v2.returns.dispute.
type DisputeReturnRequest struct {
	ReturnSN      string   `json:"return_sn"`
	Email         string   `json:"email"`
	DisputeReason string   `json:"dispute_reason"`
	DisputeText   string   `json:"dispute_text_reason,omitempty"`
	Image         []string `json:"image,omitempty"`
}

// DisputeReturnResponse represents the Shopee v2.returns.dispute response.
type DisputeReturnResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		ReturnSN string `json:"return_sn"`
	} `json:"response"`
}

// DisputeReturn submits a dispute for a return/refund request on Shopee.
func (c *Client) DisputeReturn(ctx context.Context, req DisputeReturnRequest) (*DisputeReturnResponse, error) {
	var resp DisputeReturnResponse
	if err := c.doRequest(ctx, http.MethodPost, disputeReturnPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
