package shopee

import (
	"context"
	"net/http"
)

const getShopInfoPath = "/api/v2/shop/get_shop_info"

// GetShopInfoRequest defines parameters for Shopee v2.shop.get_shop_info.
type GetShopInfoRequest struct{}

// GetShopInfoResponse represents the Shopee v2.shop.get_shop_info response.
type GetShopInfoResponse struct {
	Error      string `json:"error"`
	Message    string `json:"message"`
	RequestID  string `json:"request_id"`
	ShopName   string `json:"shop_name"`
	Region     string `json:"region"`
	Status     string `json:"status"`
	IsCB       bool   `json:"is_cb"`
	IsSip      bool   `json:"is_sip"`
	AuthTime   int64  `json:"auth_time"`
	ExpireTime int64  `json:"expire_time"`
}

// GetShopInfo fetches metadata for the authenticated shop.
func (c *Client) GetShopInfo(ctx context.Context, _ GetShopInfoRequest) (*GetShopInfoResponse, error) {
	var resp GetShopInfoResponse
	if err := c.doRequest(ctx, http.MethodGet, getShopInfoPath, nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
