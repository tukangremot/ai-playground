package shopee

import (
	"context"
	"net/http"
)

const addModelPath = "/api/v2/product/add_model"

// AddModelEntry represents a new variant/model to add to a product.
type AddModelEntry struct {
	TierIndex     []int   `json:"tier_index"`
	NormalStock   int     `json:"normal_stock"`
	OriginalPrice float64 `json:"original_price"`
	ModelSKU      string  `json:"model_sku,omitempty"`
}

// AddModelRequest defines the request body for Shopee v2.product.add_model.
type AddModelRequest struct {
	ItemID    int64           `json:"item_id"`
	ModelList []AddModelEntry `json:"model_list"`
}

// AddModelResponse represents the Shopee v2.product.add_model response.
type AddModelResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		Model []ProductModel `json:"model"`
	} `json:"response"`
}

// AddModel adds variants/models to an existing product on Shopee.
func (c *Client) AddModel(ctx context.Context, req AddModelRequest) (*AddModelResponse, error) {
	var resp AddModelResponse
	if err := c.doRequest(ctx, http.MethodPost, addModelPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
