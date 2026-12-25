package shopee

import (
	"context"
	"net/http"
)

const cancelOrderPath = "/api/v2/order/cancel_order"

// CancelOrderItem represents an item in a cancel_order request.
type CancelOrderItem struct {
	ItemID  int64 `json:"item_id"`
	ModelID int64 `json:"model_id"`
}

// CancelOrderRequest defines the request body for Shopee v2.order.cancel_order.
type CancelOrderRequest struct {
	OrderSN      string            `json:"order_sn"`
	CancelReason string            `json:"cancel_reason"`
	ItemList     []CancelOrderItem `json:"item_list,omitempty"`
}

// CancelOrderResponse represents the Shopee v2.order.cancel_order response.
type CancelOrderResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		UpdateTime int64 `json:"update_time"`
	} `json:"response"`
}

// CancelOrder cancels an order on Shopee.
func (c *Client) CancelOrder(ctx context.Context, req CancelOrderRequest) (*CancelOrderResponse, error) {
	var resp CancelOrderResponse
	if err := c.doRequest(ctx, http.MethodPost, cancelOrderPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
