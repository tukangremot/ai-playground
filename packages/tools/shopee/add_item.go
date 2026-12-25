package shopee

import (
	"context"
	"net/http"
)

const addItemPath = "/api/v2/product/add_item"

// AddItemRequest defines the request body for Shopee v2.product.add_item.
type AddItemRequest struct {
	OriginalPrice float64 `json:"original_price"`
	Description   string  `json:"description"`
	Weight        float64 `json:"weight"`
	ItemName      string  `json:"item_name"`
	ItemStatus    string  `json:"item_status,omitempty"`
	CategoryID    int64   `json:"category_id"`
	ItemSKU       string  `json:"item_sku,omitempty"`
	Condition     string  `json:"condition,omitempty"`
}

// AddItemResponse represents the Shopee v2.product.add_item response.
type AddItemResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		ItemID     int64  `json:"item_id"`
		ItemName   string `json:"item_name"`
		ItemStatus string `json:"item_status"`
	} `json:"response"`
}

// AddItem creates a new product on Shopee.
func (c *Client) AddItem(ctx context.Context, req AddItemRequest) (*AddItemResponse, error) {
	var resp AddItemResponse
	if err := c.doRequest(ctx, http.MethodPost, addItemPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
