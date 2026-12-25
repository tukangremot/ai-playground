package shopee

import (
	"context"
	"net/http"
)

const shipOrderPath = "/api/v2/logistics/ship_order"

// ShipOrderRequest defines the request body for Shopee v2.logistics.ship_order.
type ShipOrderRequest struct {
	OrderSN       string `json:"order_sn"`
	PackageNumber string `json:"package_number,omitempty"`
}

// ShipOrderResponse represents the Shopee v2.logistics.ship_order response.
type ShipOrderResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// ShipOrder arranges shipment for an order on Shopee.
func (c *Client) ShipOrder(ctx context.Context, req ShipOrderRequest) (*ShipOrderResponse, error) {
	var resp ShipOrderResponse
	if err := c.doRequest(ctx, http.MethodPost, shipOrderPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
