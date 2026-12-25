package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getReturnListPath = "/api/v2/returns/get_return_list"

// GetReturnListRequest defines query parameters for Shopee v2.returns.get_return_list.
type GetReturnListRequest struct {
	PageNo         int    `json:"page_no"`
	PageSize       int    `json:"page_size"`
	CreateTimeFrom int64  `json:"create_time_from,omitempty"`
	CreateTimeTo   int64  `json:"create_time_to,omitempty"`
	Status         string `json:"status,omitempty"`
}

// ReturnItem represents a return/refund entry in the get_return_list response.
type ReturnItem struct {
	ReturnSN     string  `json:"return_sn"`
	OrderSN      string  `json:"order_sn"`
	Reason       string  `json:"reason"`
	Status       string  `json:"status"`
	RefundAmount float64 `json:"refund_amount"`
	Currency     string  `json:"currency"`
	CreateTime   int64   `json:"create_time"`
	UpdateTime   int64   `json:"update_time"`
}

// GetReturnListResponse represents the Shopee v2.returns.get_return_list response.
type GetReturnListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		More   bool         `json:"more"`
		Return []ReturnItem `json:"return"`
	} `json:"response"`
}

// GetReturnList fetches return/refund requests from Shopee.
func (c *Client) GetReturnList(ctx context.Context, req GetReturnListRequest) (*GetReturnListResponse, error) {
	q := url.Values{}
	q.Set("page_no", strconv.Itoa(req.PageNo))
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(req.PageSize))
	}
	if req.CreateTimeFrom > 0 {
		q.Set("create_time_from", strconv.FormatInt(req.CreateTimeFrom, 10))
	}
	if req.CreateTimeTo > 0 {
		q.Set("create_time_to", strconv.FormatInt(req.CreateTimeTo, 10))
	}
	if req.Status != "" {
		q.Set("status", req.Status)
	}

	var resp GetReturnListResponse
	if err := c.doRequest(ctx, http.MethodGet, getReturnListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
