package shopee

import (
	"context"
	"fmt"

	"tools"
)

// CapabilityFunc executes a Shopee tool capability.
type CapabilityFunc func(ctx context.Context, input any) (any, error)

// Shopee wraps a Shopee API client and exposes its capabilities.
type Shopee struct {
	Capabilities map[string]CapabilityFunc
}

// Name returns the tool identifier.
func (s *Shopee) Name() string {
	return "shopee"
}

// Describe returns the capabilities along with their input and output structures.
func (s *Shopee) Describe() []tools.CapabilitySpec {
	return []tools.CapabilitySpec{
		{Name: "get_order_list", Method: "GET", Input: GetOrderListRequest{}, Output: GetOrderListResponse{}},
		{Name: "get_order_detail", Method: "GET", Input: GetOrderDetailRequest{}, Output: GetOrderDetailResponse{}},
		{Name: "get_item_list", Method: "GET", Input: GetItemListRequest{}, Output: GetItemListResponse{}},
		{Name: "get_item_base_info", Method: "GET", Input: GetItemBaseInfoRequest{}, Output: GetItemBaseInfoResponse{}},
		{Name: "get_shop_info", Method: "GET", Input: GetShopInfoRequest{}, Output: GetShopInfoResponse{}},
		{Name: "get_escrow_detail", Method: "GET", Input: GetEscrowDetailRequest{}, Output: GetEscrowDetailResponse{}},
		{Name: "get_tracking_number", Method: "GET", Input: GetTrackingNumberRequest{}, Output: GetTrackingNumberResponse{}},
		{Name: "get_return_list", Method: "GET", Input: GetReturnListRequest{}, Output: GetReturnListResponse{}},
		{Name: "add_item", Method: "POST", Input: AddItemRequest{}, Output: AddItemResponse{}},
		{Name: "update_item", Method: "POST", Input: UpdateItemRequest{}, Output: UpdateItemResponse{}},
		{Name: "update_stock", Method: "POST", Input: UpdateStockRequest{}, Output: UpdateStockResponse{}},
		{Name: "update_price", Method: "POST", Input: UpdatePriceRequest{}, Output: UpdatePriceResponse{}},
		{Name: "ship_order", Method: "POST", Input: ShipOrderRequest{}, Output: ShipOrderResponse{}},
		{Name: "cancel_order", Method: "POST", Input: CancelOrderRequest{}, Output: CancelOrderResponse{}},
		{Name: "handle_buyer_cancellation", Method: "POST", Input: HandleBuyerCancellationRequest{}, Output: HandleBuyerCancellationResponse{}},
		{Name: "delete_item", Method: "POST", Input: DeleteItemRequest{}, Output: DeleteItemResponse{}},
		{Name: "get_category", Method: "GET", Input: GetCategoryRequest{}, Output: GetCategoryResponse{}},
		{Name: "get_model_list", Method: "GET", Input: GetModelListRequest{}, Output: GetModelListResponse{}},
		{Name: "add_model", Method: "POST", Input: AddModelRequest{}, Output: AddModelResponse{}},
		{Name: "update_model", Method: "POST", Input: UpdateModelRequest{}, Output: UpdateModelResponse{}},
		{Name: "add_discount", Method: "POST", Input: AddDiscountRequest{}, Output: AddDiscountResponse{}},
		{Name: "add_discount_item", Method: "POST", Input: AddDiscountItemRequest{}, Output: AddDiscountItemResponse{}},
		{Name: "update_discount_item", Method: "POST", Input: UpdateDiscountItemRequest{}, Output: UpdateDiscountItemResponse{}},
		{Name: "get_discount_list", Method: "GET", Input: GetDiscountListRequest{}, Output: GetDiscountListResponse{}},
		{Name: "add_voucher", Method: "POST", Input: AddVoucherRequest{}, Output: AddVoucherResponse{}},
		{Name: "update_voucher", Method: "POST", Input: UpdateVoucherRequest{}, Output: UpdateVoucherResponse{}},
		{Name: "get_voucher_list", Method: "GET", Input: GetVoucherListRequest{}, Output: GetVoucherListResponse{}},
		{Name: "confirm_return", Method: "POST", Input: ConfirmReturnRequest{}, Output: ConfirmReturnResponse{}},
		{Name: "dispute_return", Method: "POST", Input: DisputeReturnRequest{}, Output: DisputeReturnResponse{}},
		{Name: "upload_image", Method: "POST", Input: UploadImageRequest{}, Output: UploadImageResponse{}},
		{Name: "get_conversation_list", Method: "GET", Input: GetConversationListRequest{}, Output: GetConversationListResponse{}},
		{Name: "send_message", Method: "POST", Input: SendMessageRequest{}, Output: SendMessageResponse{}},
	}
}

// FormatList returns a formatted list representation of the tool and its capabilities.
func (s *Shopee) FormatList() string {
	return tools.FormatToolList(s)
}

func wrapCapability[Req any, Resp any](fn func(context.Context, Req) (Resp, error)) CapabilityFunc {
	return func(ctx context.Context, input any) (any, error) {
		req, ok := input.(Req)
		if !ok {
			var zero Req
			return nil, fmt.Errorf("expected %T, got %T", zero, input)
		}
		return fn(ctx, req)
	}
}

// NewShopee creates a Shopee tool with registered capabilities.
func NewShopee(client *Client) tools.Tools {
	return &Shopee{
		Capabilities: map[string]CapabilityFunc{
			"get_order_list":      wrapCapability(client.GetOrderList),
			"get_order_detail":    wrapCapability(client.GetOrderDetail),
			"get_item_list":       wrapCapability(client.GetItemList),
			"get_item_base_info":  wrapCapability(client.GetItemBaseInfo),
			"get_shop_info":       wrapCapability(client.GetShopInfo),
			"get_escrow_detail":   wrapCapability(client.GetEscrowDetail),
			"get_tracking_number": wrapCapability(client.GetTrackingNumber),
			"get_return_list":     wrapCapability(client.GetReturnList),
			"add_item":            wrapCapability(client.AddItem),
			"update_item":         wrapCapability(client.UpdateItem),
			"update_stock":        wrapCapability(client.UpdateStock),
			"update_price":        wrapCapability(client.UpdatePrice),
			"ship_order":                wrapCapability(client.ShipOrder),
			"cancel_order":              wrapCapability(client.CancelOrder),
			"handle_buyer_cancellation": wrapCapability(client.HandleBuyerCancellation),
			"delete_item":               wrapCapability(client.DeleteItem),
			"get_category":              wrapCapability(client.GetCategory),
			"get_model_list":            wrapCapability(client.GetModelList),
			"add_model":                 wrapCapability(client.AddModel),
			"update_model":              wrapCapability(client.UpdateModel),
			"add_discount":              wrapCapability(client.AddDiscount),
			"add_discount_item":         wrapCapability(client.AddDiscountItem),
			"update_discount_item":      wrapCapability(client.UpdateDiscountItem),
			"get_discount_list":         wrapCapability(client.GetDiscountList),
			"add_voucher":               wrapCapability(client.AddVoucher),
			"update_voucher":            wrapCapability(client.UpdateVoucher),
			"get_voucher_list":          wrapCapability(client.GetVoucherList),
			"confirm_return":            wrapCapability(client.ConfirmReturn),
			"dispute_return":            wrapCapability(client.DisputeReturn),
			"upload_image":              wrapCapability(client.UploadImage),
			"get_conversation_list":     wrapCapability(client.GetConversationList),
			"send_message":              wrapCapability(client.SendMessage),
		},
	}
}
