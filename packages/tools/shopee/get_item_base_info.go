package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const getItemBaseInfoPath = "/api/v2/product/get_item_base_info"

// GetItemBaseInfoRequest defines query parameters for Shopee v2.product.get_item_base_info.
type GetItemBaseInfoRequest struct {
	ItemIDList []int64 `json:"item_id_list"`
}

// ItemBaseInfo represents basic product details from Shopee.
type ItemBaseInfo struct {
	ItemID      int64   `json:"item_id"`
	CategoryID  int64   `json:"category_id"`
	ItemName    string  `json:"item_name"`
	Description string  `json:"description"`
	ItemSKU     string  `json:"item_sku"`
	CreateTime  int64   `json:"create_time"`
	UpdateTime  int64   `json:"update_time"`
	ItemStatus  string  `json:"item_status"`
	Weight      float64 `json:"weight"`
}

// GetItemBaseInfoResponse represents the Shopee v2.product.get_item_base_info response.
type GetItemBaseInfoResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		ItemList []ItemBaseInfo `json:"item_list"`
	} `json:"response"`
}

// GetItemBaseInfo fetches base information for up to 50 item_id values.
func (c *Client) GetItemBaseInfo(ctx context.Context, req GetItemBaseInfoRequest) (*GetItemBaseInfoResponse, error) {
	ids := make([]string, len(req.ItemIDList))
	for i, id := range req.ItemIDList {
		ids[i] = strconv.FormatInt(id, 10)
	}

	q := url.Values{}
	q.Set("item_id_list", strings.Join(ids, ","))

	var resp GetItemBaseInfoResponse
	if err := c.doRequest(ctx, http.MethodGet, getItemBaseInfoPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
