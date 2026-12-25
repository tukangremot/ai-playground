package shopee

import (
	"context"
	"net/http"
)

const updateItemPath = "/api/v2/product/update_item"

// UpdateItemRequest defines the request body for Shopee v2.product.update_item.
type UpdateItemRequest struct {
	ItemID      int64   `json:"item_id"`
	ItemName    string  `json:"item_name,omitempty"`
	Description string  `json:"description,omitempty"`
	Weight      float64 `json:"weight,omitempty"`
	CategoryID  int64   `json:"category_id,omitempty"`
	ItemSKU     string  `json:"item_sku,omitempty"`
	ItemStatus  string  `json:"item_status,omitempty"`
}

// UpdateItemResponse represents the Shopee v2.product.update_item response.
type UpdateItemResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		ItemID     int64  `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemStatus string `json:"item_status"`
	} `json:"response"`
}

// UpdateItem updates an existing product on Shopee.
func (c *Client) UpdateItem(ctx context.Context, req UpdateItemRequest) (*UpdateItemResponse, error) {
	var resp UpdateItemResponse
	if err := c.doRequest(ctx, http.MethodPost, updateItemPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
