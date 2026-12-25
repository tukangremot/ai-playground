package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getVoucherListPath = "/api/v2/voucher/get_voucher_list"

// GetVoucherListRequest defines query parameters for Shopee v2.voucher.get_voucher_list.
type GetVoucherListRequest struct {
	Status   string `json:"status"`
	PageNo   int    `json:"page_no"`
	PageSize int    `json:"page_size"`
}

// VoucherSummary represents a voucher summary entry.
type VoucherSummary struct {
	VoucherID     int64  `json:"voucher_id"`
	VoucherCode   string `json:"voucher_code"`
	VoucherName   string `json:"voucher_name"`
	VoucherType   int    `json:"voucher_type"`
	StartTime     int64  `json:"start_time"`
	EndTime       int64  `json:"end_time"`
	CurrentStatus string `json:"current_status"`
}

// GetVoucherListResponse represents the Shopee v2.voucher.get_voucher_list response.
type GetVoucherListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		More        bool             `json:"more"`
		VoucherList []VoucherSummary `json:"voucher_list"`
	} `json:"response"`
}

// GetVoucherList fetches shop vouchers from Shopee.
func (c *Client) GetVoucherList(ctx context.Context, req GetVoucherListRequest) (*GetVoucherListResponse, error) {
	q := url.Values{}
	if req.Status != "" {
		q.Set("status", req.Status)
	}
	q.Set("page_no", strconv.Itoa(req.PageNo))
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(req.PageSize))
	}

	var resp GetVoucherListResponse
	if err := c.doRequest(ctx, http.MethodGet, getVoucherListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
