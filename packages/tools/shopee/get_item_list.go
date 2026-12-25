package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getItemListPath = "/api/v2/product/get_item_list"

// GetItemListRequest defines query parameters for Shopee v2.product.get_item_list.
type GetItemListRequest struct {
	Offset         int    `json:"offset"`
	PageSize       int    `json:"page_size"`
	ItemStatus     string `json:"item_status"`
	UpdateTimeFrom int64  `json:"update_time_from,omitempty"`
	UpdateTimeTo   int64  `json:"update_time_to,omitempty"`
}

// ItemListEntry represents a product entry in the get_item_list response.
type ItemListEntry struct {
	ItemID     int64  `json:"item_id"`
	ItemStatus string `json:"item_status"`
	UpdateTime int64  `json:"update_time"`
}

// GetItemListResponse represents the Shopee v2.product.get_item_list response.
type GetItemListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		Item        []ItemListEntry `json:"item"`
		TotalCount  int             `json:"total_count"`
		HasNextPage bool            `json:"has_next_page"`
		NextOffset  int             `json:"next_offset"`
	} `json:"response"`
}

// GetItemList fetches a paginated list of products from Shopee.
func (c *Client) GetItemList(ctx context.Context, req GetItemListRequest) (*GetItemListResponse, error) {
	q := url.Values{}
	q.Set("offset", strconv.Itoa(req.Offset))
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(req.PageSize))
	}
	if req.ItemStatus != "" {
		q.Set("item_status", req.ItemStatus)
	}
	if req.UpdateTimeFrom > 0 {
		q.Set("update_time_from", strconv.FormatInt(req.UpdateTimeFrom, 10))
	}
	if req.UpdateTimeTo > 0 {
		q.Set("update_time_to", strconv.FormatInt(req.UpdateTimeTo, 10))
	}

	var resp GetItemListResponse
	if err := c.doRequest(ctx, http.MethodGet, getItemListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
