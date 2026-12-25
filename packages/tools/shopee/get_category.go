package shopee

import (
	"context"
	"net/http"
	"net/url"
)

const getCategoryPath = "/api/v2/product/get_category"

// GetCategoryRequest defines query parameters for Shopee v2.product.get_category.
type GetCategoryRequest struct {
	Language string `json:"language,omitempty"`
}

// Category represents a product category on Shopee.
type Category struct {
	CategoryID           int64  `json:"category_id"`
	ParentCategoryID     int64  `json:"parent_category_id"`
	OriginalCategoryName string `json:"original_category_name"`
	DisplayCategoryName  string `json:"display_category_name"`
	HasChildren          bool   `json:"has_children"`
}

// GetCategoryResponse represents the Shopee v2.product.get_category response.
type GetCategoryResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		CategoryList []Category `json:"category_list"`
	} `json:"response"`
}

// GetCategory fetches product categories from Shopee.
func (c *Client) GetCategory(ctx context.Context, req GetCategoryRequest) (*GetCategoryResponse, error) {
	q := url.Values{}
	if req.Language != "" {
		q.Set("language", req.Language)
	}

	var resp GetCategoryResponse
	if err := c.doRequest(ctx, http.MethodGet, getCategoryPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
