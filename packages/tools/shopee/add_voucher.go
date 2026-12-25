package shopee

import (
	"context"
	"net/http"
)

const addVoucherPath = "/api/v2/voucher/add_voucher"

// AddVoucherRequest defines the request body for Shopee v2.voucher.add_voucher.
type AddVoucherRequest struct {
	VoucherName      string  `json:"voucher_name"`
	VoucherCode      string  `json:"voucher_code"`
	StartTime        int64   `json:"start_time"`
	EndTime          int64   `json:"end_time"`
	VoucherType      int     `json:"voucher_type"`
	RewardType       int     `json:"reward_type"`
	UsageQuantity    int     `json:"usage_quantity"`
	MinBasketPrice   float64 `json:"min_basket_price"`
	DiscountAmount   float64 `json:"discount_amount,omitempty"`
	Percentage       int     `json:"percentage,omitempty"`
	MaxPrice         float64 `json:"max_price,omitempty"`
}

// AddVoucherResponse represents the Shopee v2.voucher.add_voucher response.
type AddVoucherResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		VoucherID int64 `json:"voucher_id"`
	} `json:"response"`
}

// AddVoucher creates a new shop voucher on Shopee.
func (c *Client) AddVoucher(ctx context.Context, req AddVoucherRequest) (*AddVoucherResponse, error) {
	var resp AddVoucherResponse
	if err := c.doRequest(ctx, http.MethodPost, addVoucherPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
