package shopee

import (
	"context"
	"net/http"
	"net/url"
)

const getTrackingNumberPath = "/api/v2/logistics/get_tracking_number"

// GetTrackingNumberRequest defines query parameters for Shopee v2.logistics.get_tracking_number.
type GetTrackingNumberRequest struct {
	OrderSN       string `json:"order_sn"`
	PackageNumber string `json:"package_number,omitempty"`
}

// GetTrackingNumberResponse represents the Shopee v2.logistics.get_tracking_number response.
type GetTrackingNumberResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		TrackingNumber          string `json:"tracking_number"`
		PlpNumber               string `json:"plp_number"`
		FirstMileTrackingNumber string `json:"first_mile_tracking_number"`
	} `json:"response"`
}

// GetTrackingNumber fetches the logistics tracking number for an order.
func (c *Client) GetTrackingNumber(ctx context.Context, req GetTrackingNumberRequest) (*GetTrackingNumberResponse, error) {
	q := url.Values{}
	q.Set("order_sn", req.OrderSN)
	if req.PackageNumber != "" {
		q.Set("package_number", req.PackageNumber)
	}

	var resp GetTrackingNumberResponse
	if err := c.doRequest(ctx, http.MethodGet, getTrackingNumberPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
