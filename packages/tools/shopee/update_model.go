package shopee

import (
	"context"
	"net/http"
)

const updateModelPath = "/api/v2/product/update_model"

// UpdateModelEntry represents a variant/model SKU update.
type UpdateModelEntry struct {
	ModelID  int64  `json:"model_id"`
	ModelSKU string `json:"model_sku"`
}

// UpdateModelRequest defines the request body for Shopee v2.product.update_model.
type UpdateModelRequest struct {
	ItemID int64              `json:"item_id"`
	Model  []UpdateModelEntry `json:"model"`
}

// UpdateModelResponse represents the Shopee v2.product.update_model response.
type UpdateModelResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// UpdateModel updates variant/model SKUs for a product on Shopee.
func (c *Client) UpdateModel(ctx context.Context, req UpdateModelRequest) (*UpdateModelResponse, error) {
	var resp UpdateModelResponse
	if err := c.doRequest(ctx, http.MethodPost, updateModelPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
