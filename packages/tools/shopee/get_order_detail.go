package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

const getOrderDetailPath = "/api/v2/order/get_order_detail"

// GetOrderDetailRequest defines query parameters for Shopee v2.order.get_order_detail.
type GetOrderDetailRequest struct {
	OrderSNList            []string `json:"order_sn_list"`
	ResponseOptionalFields string   `json:"response_optional_fields,omitempty"`
}

// RecipientAddress represents the shipping address in an order detail.
type RecipientAddress struct {
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	Town        string `json:"town"`
	District    string `json:"district"`
	City        string `json:"city"`
	State       string `json:"state"`
	Region      string `json:"region"`
	Zipcode     string `json:"zipcode"`
	FullAddress string `json:"full_address"`
}

// OrderItem represents a line item in an order detail.
type OrderItem struct {
	ItemID               int64   `json:"item_id"`
	ItemName             string  `json:"item_name"`
	ItemSKU              string  `json:"item_sku"`
	ModelID              int64   `json:"model_id"`
	ModelName            string  `json:"model_name"`
	ModelSKU             string  `json:"model_sku"`
	ModelQuantity        int     `json:"model_quantity_purchased"`
	ModelOriginalPrice   float64 `json:"model_original_price"`
	ModelDiscountedPrice float64 `json:"model_discounted_price"`
}

// OrderDetail represents a detailed order record from Shopee.
type OrderDetail struct {
	OrderSN          string           `json:"order_sn"`
	OrderStatus      string           `json:"order_status"`
	Region           string           `json:"region"`
	Currency         string           `json:"currency"`
	TotalAmount      float64          `json:"total_amount"`
	PaymentMethod    string           `json:"payment_method"`
	ShippingCarrier  string           `json:"shipping_carrier"`
	CreateTime       int64            `json:"create_time"`
	UpdateTime       int64            `json:"update_time"`
	BuyerUserID      int64            `json:"buyer_user_id"`
	BuyerUsername    string           `json:"buyer_username"`
	RecipientAddress RecipientAddress `json:"recipient_address"`
	ItemList         []OrderItem      `json:"item_list"`
}

// GetOrderDetailResponse represents the Shopee v2.order.get_order_detail response.
type GetOrderDetailResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		OrderList []OrderDetail `json:"order_list"`
	} `json:"response"`
}

// GetOrderDetail fetches full details for up to 50 order_sn values from Shopee.
func (c *Client) GetOrderDetail(ctx context.Context, req GetOrderDetailRequest) (*GetOrderDetailResponse, error) {
	q := url.Values{}
	q.Set("order_sn_list", strings.Join(req.OrderSNList, ","))
	if req.ResponseOptionalFields != "" {
		q.Set("response_optional_fields", req.ResponseOptionalFields)
	}

	var resp GetOrderDetailResponse
	if err := c.doRequest(ctx, http.MethodGet, getOrderDetailPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
