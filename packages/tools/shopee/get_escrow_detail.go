package shopee

import (
	"context"
	"net/http"
	"net/url"
)

const getEscrowDetailPath = "/api/v2/payment/get_escrow_detail"

// GetEscrowDetailRequest defines query parameters for Shopee v2.payment.get_escrow_detail.
type GetEscrowDetailRequest struct {
	OrderSN string `json:"order_sn"`
}

// OrderIncome represents the financial breakdown for an order.
type OrderIncome struct {
	EscrowAmount        float64 `json:"escrow_amount"`
	BuyerTotalAmount    float64 `json:"buyer_total_amount"`
	OriginalPrice       float64 `json:"original_price"`
	SellerDiscount      float64 `json:"seller_discount"`
	ShopeeDiscount      float64 `json:"shopee_discount"`
	VoucherFromSeller   float64 `json:"voucher_from_seller"`
	VoucherFromShopee   float64 `json:"voucher_from_shopee"`
	CommissionFee       float64 `json:"commission_fee"`
	ServiceFee          float64 `json:"service_fee"`
	SellerTransactionFee float64 `json:"seller_transaction_fee"`
	ActualShippingFee   float64 `json:"actual_shipping_fee"`
}

// GetEscrowDetailResponse represents the Shopee v2.payment.get_escrow_detail response.
type GetEscrowDetailResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		OrderSN     string      `json:"order_sn"`
		BuyerName   string      `json:"buyer_user_name"`
		OrderIncome OrderIncome `json:"order_income"`
	} `json:"response"`
}

// GetEscrowDetail fetches payment and escrow breakdown for a single order.
func (c *Client) GetEscrowDetail(ctx context.Context, req GetEscrowDetailRequest) (*GetEscrowDetailResponse, error) {
	q := url.Values{}
	q.Set("order_sn", req.OrderSN)

	var resp GetEscrowDetailResponse
	if err := c.doRequest(ctx, http.MethodGet, getEscrowDetailPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
