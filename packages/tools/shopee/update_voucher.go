package shopee

import (
	"context"
	"net/http"
)

const updateVoucherPath = "/api/v2/voucher/update_voucher"

// UpdateVoucherRequest defines the request body for Shopee v2.voucher.update_voucher.
type UpdateVoucherRequest struct {
	VoucherID      int64   `json:"voucher_id"`
	VoucherName    string  `json:"voucher_name,omitempty"`
	StartTime      int64   `json:"start_time,omitempty"`
	EndTime        int64   `json:"end_time,omitempty"`
	UsageQuantity  int     `json:"usage_quantity,omitempty"`
	MinBasketPrice float64 `json:"min_basket_price,omitempty"`
}

// UpdateVoucherResponse represents the Shopee v2.voucher.update_voucher response.
type UpdateVoucherResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		VoucherID int64 `json:"voucher_id"`
	} `json:"response"`
}

// UpdateVoucher updates an existing shop voucher on Shopee.
func (c *Client) UpdateVoucher(ctx context.Context, req UpdateVoucherRequest) (*UpdateVoucherResponse, error) {
	var resp UpdateVoucherResponse
	if err := c.doRequest(ctx, http.MethodPost, updateVoucherPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
