package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getDiscountListPath = "/api/v2/discount/get_discount_list"

// GetDiscountListRequest defines query parameters for Shopee v2.discount.get_discount_list.
type GetDiscountListRequest struct {
	DiscountStatus string `json:"discount_status"`
	PageNo         int    `json:"page_no"`
	PageSize       int    `json:"page_size"`
}

// DiscountSummary represents a discount promotion summary.
type DiscountSummary struct {
	DiscountID   int64  `json:"discount_id"`
	DiscountName string `json:"discount_name"`
	Status       string `json:"status"`
	StartTime    int64  `json:"start_time"`
	EndTime      int64  `json:"end_time"`
}

// GetDiscountListResponse represents the Shopee v2.discount.get_discount_list response.
type GetDiscountListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		More         bool              `json:"more"`
		DiscountList []DiscountSummary `json:"discount_list"`
	} `json:"response"`
}

// GetDiscountList fetches discount promotions from Shopee.
func (c *Client) GetDiscountList(ctx context.Context, req GetDiscountListRequest) (*GetDiscountListResponse, error) {
	q := url.Values{}
	if req.DiscountStatus != "" {
		q.Set("discount_status", req.DiscountStatus)
	}
	q.Set("page_no", strconv.Itoa(req.PageNo))
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(req.PageSize))
	}

	var resp GetDiscountListResponse
	if err := c.doRequest(ctx, http.MethodGet, getDiscountListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
