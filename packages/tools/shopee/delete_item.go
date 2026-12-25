package shopee

import (
	"context"
	"net/http"
)

const deleteItemPath = "/api/v2/product/delete_item"

// DeleteItemRequest defines the request body for Shopee v2.product.delete_item.
type DeleteItemRequest struct {
	ItemID int64 `json:"item_id"`
}

// DeleteItemResponse represents the Shopee v2.product.delete_item response.
type DeleteItemResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// DeleteItem deletes a product from Shopee.
func (c *Client) DeleteItem(ctx context.Context, req DeleteItemRequest) (*DeleteItemResponse, error) {
	var resp DeleteItemResponse
	if err := c.doRequest(ctx, http.MethodPost, deleteItemPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
