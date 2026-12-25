package shopee

import (
	"context"
	"net/http"
)

const addDiscountPath = "/api/v2/discount/add_discount"

// AddDiscountRequest defines the request body for Shopee v2.discount.add_discount.
type AddDiscountRequest struct {
	DiscountName string `json:"discount_name"`
	StartTime    int64  `json:"start_time"`
	EndTime      int64  `json:"end_time"`
}

// AddDiscountResponse represents the Shopee v2.discount.add_discount response.
type AddDiscountResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		DiscountID int64 `json:"discount_id"`
	} `json:"response"`
}

// AddDiscount creates a new discount promotion on Shopee.
func (c *Client) AddDiscount(ctx context.Context, req AddDiscountRequest) (*AddDiscountResponse, error) {
	var resp AddDiscountResponse
	if err := c.doRequest(ctx, http.MethodPost, addDiscountPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
