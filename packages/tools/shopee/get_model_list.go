package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getModelListPath = "/api/v2/product/get_model_list"

// GetModelListRequest defines query parameters for Shopee v2.product.get_model_list.
type GetModelListRequest struct {
	ItemID int64 `json:"item_id"`
}

// ProductModel represents a variant/model of a product on Shopee.
type ProductModel struct {
	ModelID   int64   `json:"model_id"`
	ModelSKU  string  `json:"model_sku"`
	TierIndex []int   `json:"tier_index"`
	Price     float64 `json:"price"`
	Stock     int     `json:"stock"`
}

// GetModelListResponse represents the Shopee v2.product.get_model_list response.
type GetModelListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		Model []ProductModel `json:"model"`
	} `json:"response"`
}

// GetModelList fetches variants/models for a product on Shopee.
func (c *Client) GetModelList(ctx context.Context, req GetModelListRequest) (*GetModelListResponse, error) {
	q := url.Values{}
	q.Set("item_id", strconv.FormatInt(req.ItemID, 10))

	var resp GetModelListResponse
	if err := c.doRequest(ctx, http.MethodGet, getModelListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
