package shopee

import (
	"context"
	"net/http"
)

const updatePricePath = "/api/v2/product/update_price"

// PriceEntry represents a single model's price update.
type PriceEntry struct {
	ModelID       int64   `json:"model_id,omitempty"`
	OriginalPrice float64 `json:"original_price"`
}

// UpdatePriceRequest defines the request body for Shopee v2.product.update_price.
type UpdatePriceRequest struct {
	ItemID    int64        `json:"item_id"`
	PriceList []PriceEntry `json:"price_list"`
}

// UpdatePriceResponse represents the Shopee v2.product.update_price response.
type UpdatePriceResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		FailureList []struct {
			ModelID      int64  `json:"model_id"`
			FailedReason string `json:"failed_reason"`
		} `json:"failure_list"`
		SuccessList []struct {
			ModelID       int64   `json:"model_id"`
			OriginalPrice float64 `json:"original_price"`
		} `json:"success_list"`
	} `json:"response"`
}

// UpdatePrice updates prices for a product on Shopee.
func (c *Client) UpdatePrice(ctx context.Context, req UpdatePriceRequest) (*UpdatePriceResponse, error) {
	var resp UpdatePriceResponse
	if err := c.doRequest(ctx, http.MethodPost, updatePricePath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
