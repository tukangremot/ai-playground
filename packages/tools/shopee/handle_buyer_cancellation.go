package shopee

import (
	"context"
	"net/http"
)

const handleBuyerCancellationPath = "/api/v2/order/handle_buyer_cancellation"

// HandleBuyerCancellationRequest defines the request body for Shopee v2.order.handle_buyer_cancellation.
type HandleBuyerCancellationRequest struct {
	OrderSN   string `json:"order_sn"`
	Operation string `json:"operation"`
}

// HandleBuyerCancellationResponse represents the Shopee v2.order.handle_buyer_cancellation response.
type HandleBuyerCancellationResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		UpdateTime int64 `json:"update_time"`
	} `json:"response"`
}

// HandleBuyerCancellation accepts or rejects a buyer's cancellation request.
func (c *Client) HandleBuyerCancellation(ctx context.Context, req HandleBuyerCancellationRequest) (*HandleBuyerCancellationResponse, error) {
	var resp HandleBuyerCancellationResponse
	if err := c.doRequest(ctx, http.MethodPost, handleBuyerCancellationPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
