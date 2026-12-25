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
		{Name: "get_order_list", Input: GetOrderListRequest{}, Output: GetOrderListResponse{}},
		{Name: "get_order_detail", Input: GetOrderDetailRequest{}, Output: GetOrderDetailResponse{}},
		{Name: "get_item_list", Input: GetItemListRequest{}, Output: GetItemListResponse{}},
		{Name: "get_item_base_info", Input: GetItemBaseInfoRequest{}, Output: GetItemBaseInfoResponse{}},
		{Name: "get_shop_info", Input: GetShopInfoRequest{}, Output: GetShopInfoResponse{}},
		{Name: "get_escrow_detail", Input: GetEscrowDetailRequest{}, Output: GetEscrowDetailResponse{}},
		{Name: "get_tracking_number", Input: GetTrackingNumberRequest{}, Output: GetTrackingNumberResponse{}},
		{Name: "get_return_list", Input: GetReturnListRequest{}, Output: GetReturnListResponse{}},
		{Name: "add_item", Input: AddItemRequest{}, Output: AddItemResponse{}},
		{Name: "update_item", Input: UpdateItemRequest{}, Output: UpdateItemResponse{}},
		{Name: "update_stock", Input: UpdateStockRequest{}, Output: UpdateStockResponse{}},
		{Name: "update_price", Input: UpdatePriceRequest{}, Output: UpdatePriceResponse{}},
		{Name: "ship_order", Input: ShipOrderRequest{}, Output: ShipOrderResponse{}},
		{Name: "cancel_order", Input: CancelOrderRequest{}, Output: CancelOrderResponse{}},
		{Name: "handle_buyer_cancellation", Input: HandleBuyerCancellationRequest{}, Output: HandleBuyerCancellationResponse{}},
		{Name: "delete_item", Input: DeleteItemRequest{}, Output: DeleteItemResponse{}},
		{Name: "get_category", Input: GetCategoryRequest{}, Output: GetCategoryResponse{}},
		{Name: "get_model_list", Input: GetModelListRequest{}, Output: GetModelListResponse{}},
		{Name: "add_model", Input: AddModelRequest{}, Output: AddModelResponse{}},
		{Name: "update_model", Input: UpdateModelRequest{}, Output: UpdateModelResponse{}},
		{Name: "add_discount", Input: AddDiscountRequest{}, Output: AddDiscountResponse{}},
		{Name: "add_discount_item", Input: AddDiscountItemRequest{}, Output: AddDiscountItemResponse{}},
		{Name: "update_discount_item", Input: UpdateDiscountItemRequest{}, Output: UpdateDiscountItemResponse{}},
		{Name: "get_discount_list", Input: GetDiscountListRequest{}, Output: GetDiscountListResponse{}},
		{Name: "add_voucher", Input: AddVoucherRequest{}, Output: AddVoucherResponse{}},
		{Name: "update_voucher", Input: UpdateVoucherRequest{}, Output: UpdateVoucherResponse{}},
		{Name: "get_voucher_list", Input: GetVoucherListRequest{}, Output: GetVoucherListResponse{}},
		{Name: "confirm_return", Input: ConfirmReturnRequest{}, Output: ConfirmReturnResponse{}},
		{Name: "dispute_return", Input: DisputeReturnRequest{}, Output: DisputeReturnResponse{}},
		{Name: "upload_image", Input: UploadImageRequest{}, Output: UploadImageResponse{}},
		{Name: "get_conversation_list", Input: GetConversationListRequest{}, Output: GetConversationListResponse{}},
		{Name: "send_message", Input: SendMessageRequest{}, Output: SendMessageResponse{}},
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
