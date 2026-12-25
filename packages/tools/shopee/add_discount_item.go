package shopee

import (
	"context"
	"net/http"
)

const addDiscountItemPath = "/api/v2/discount/add_discount_item"

// DiscountItemEntry represents an item to add to a discount promotion.
type DiscountItemEntry struct {
	ItemID             int64   `json:"item_id"`
	ModelID            int64   `json:"model_id,omitempty"`
	ItemPromotionPrice float64 `json:"item_promotion_price"`
	PurchaseLimit      int     `json:"purchase_limit,omitempty"`
}

// AddDiscountItemRequest defines the request body for Shopee v2.discount.add_discount_item.
type AddDiscountItemRequest struct {
	DiscountID int64               `json:"discount_id"`
	ItemList   []DiscountItemEntry `json:"item_list"`
}

// AddDiscountItemResponse represents the Shopee v2.discount.add_discount_item response.
type AddDiscountItemResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		DiscountID int64 `json:"discount_id"`
		Count      int   `json:"count"`
	} `json:"response"`
}

// AddDiscountItem adds items to an existing discount promotion on Shopee.
func (c *Client) AddDiscountItem(ctx context.Context, req AddDiscountItemRequest) (*AddDiscountItemResponse, error) {
	var resp AddDiscountItemResponse
	if err := c.doRequest(ctx, http.MethodPost, addDiscountItemPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
