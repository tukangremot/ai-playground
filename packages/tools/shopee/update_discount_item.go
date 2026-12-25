package shopee

import (
	"context"
	"net/http"
)

const updateDiscountItemPath = "/api/v2/discount/update_discount_item"

// UpdateDiscountItemRequest defines the request body for Shopee v2.discount.update_discount_item.
type UpdateDiscountItemRequest struct {
	DiscountID int64               `json:"discount_id"`
	ItemList   []DiscountItemEntry `json:"item_list"`
}

// UpdateDiscountItemResponse represents the Shopee v2.discount.update_discount_item response.
type UpdateDiscountItemResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		DiscountID int64 `json:"discount_id"`
		Count      int   `json:"count"`
	} `json:"response"`
}

// UpdateDiscountItem updates items in an existing discount promotion on Shopee.
func (c *Client) UpdateDiscountItem(ctx context.Context, req UpdateDiscountItemRequest) (*UpdateDiscountItemResponse, error) {
	var resp UpdateDiscountItemResponse
	if err := c.doRequest(ctx, http.MethodPost, updateDiscountItemPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
