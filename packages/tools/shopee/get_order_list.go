package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getOrderListPath = "/api/v2/order/get_order_list"

// GetOrderListRequest defines query parameters for Shopee v2.order.get_order_list.
type GetOrderListRequest struct {
	TimeRangeField            string `json:"time_range_field"`
	TimeFrom                  int64  `json:"time_from"`
	TimeTo                    int64  `json:"time_to"`
	PageSize                  int    `json:"page_size"`
	Cursor                    string `json:"cursor,omitempty"`
	OrderStatus               string `json:"order_status,omitempty"`
	ResponseOptionalFields    string `json:"response_optional_fields,omitempty"`
	RequestOrderStatusPending bool   `json:"request_order_status_pending,omitempty"`
	LogisticsChannelID        int64  `json:"logistics_channel_id,omitempty"`
}

// OrderListItem represents an order entry in the get_order_list response.
type OrderListItem struct {
	OrderSN     string `json:"order_sn"`
	OrderStatus string `json:"order_status,omitempty"`
}

// GetOrderListResponse represents the Shopee v2.order.get_order_list response.
type GetOrderListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		More       bool            `json:"more"`
		NextCursor string          `json:"next_cursor"`
		OrderList  []OrderListItem `json:"order_list"`
	} `json:"response"`
}

// GetOrderList fetches orders within the given time range from Shopee.
func (c *Client) GetOrderList(ctx context.Context, req GetOrderListRequest) (*GetOrderListResponse, error) {
	timeRangeField := req.TimeRangeField
	if timeRangeField == "" {
		timeRangeField = "create_time"
	}

	q := url.Values{}
	q.Set("time_range_field", timeRangeField)
	q.Set("time_from", strconv.FormatInt(req.TimeFrom, 10))
	q.Set("time_to", strconv.FormatInt(req.TimeTo, 10))
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(req.PageSize))
	}
	if req.Cursor != "" {
		q.Set("cursor", req.Cursor)
	}
	if req.OrderStatus != "" {
		q.Set("order_status", req.OrderStatus)
	}
	if req.ResponseOptionalFields != "" {
		q.Set("response_optional_fields", req.ResponseOptionalFields)
	}
	if req.RequestOrderStatusPending {
		q.Set("request_order_status_pending", "true")
	}
	if req.LogisticsChannelID > 0 {
		q.Set("logistics_channel_id", strconv.FormatInt(req.LogisticsChannelID, 10))
	}

	var resp GetOrderListResponse
	if err := c.doRequest(ctx, http.MethodGet, getOrderListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
