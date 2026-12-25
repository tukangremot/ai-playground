package shopee

import (
	"context"
	"net/http"
)

const updateStockPath = "/api/v2/product/update_stock"

// StockEntry represents a single model's stock update.
type StockEntry struct {
	ModelID     int64 `json:"model_id,omitempty"`
	NormalStock int   `json:"normal_stock"`
}

// UpdateStockRequest defines the request body for Shopee v2.product.update_stock.
type UpdateStockRequest struct {
	ItemID    int64        `json:"item_id"`
	StockList []StockEntry `json:"stock_list"`
}

// UpdateStockResponse represents the Shopee v2.product.update_stock response.
type UpdateStockResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		FailureList []struct {
			ModelID      int64  `json:"model_id"`
			FailedReason string `json:"failed_reason"`
		} `json:"failure_list"`
		SuccessList []struct {
			ModelID int64 `json:"model_id"`
			Stock   int   `json:"stock"`
		} `json:"success_list"`
	} `json:"response"`
}

// UpdateStock updates stock levels for a product on Shopee.
func (c *Client) UpdateStock(ctx context.Context, req UpdateStockRequest) (*UpdateStockResponse, error) {
	var resp UpdateStockResponse
	if err := c.doRequest(ctx, http.MethodPost, updateStockPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
