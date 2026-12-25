package shopee

import (
	"context"
	"net/http"
)

const confirmReturnPath = "/api/v2/returns/confirm"

// ConfirmReturnRequest defines the request body for Shopee v2.returns.confirm.
type ConfirmReturnRequest struct {
	ReturnSN string `json:"return_sn"`
}

// ConfirmReturnResponse represents the Shopee v2.returns.confirm response.
type ConfirmReturnResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		ReturnSN string `json:"return_sn"`
	} `json:"response"`
}

// ConfirmReturn confirms a return/refund request on Shopee.
func (c *Client) ConfirmReturn(ctx context.Context, req ConfirmReturnRequest) (*ConfirmReturnResponse, error) {
	var resp ConfirmReturnResponse
	if err := c.doRequest(ctx, http.MethodPost, confirmReturnPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
