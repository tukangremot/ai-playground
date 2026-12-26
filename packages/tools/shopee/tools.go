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
		{Name: "get_order_list", Method: "GET", Description: "Retrieve Shopee sales orders, order history, and transactions by date range or status.", Tags: []string{"sales", "orders", "transactions", "reporting", "sync"}, Input: GetOrderListRequest{}, Output: GetOrderListResponse{}},
		{Name: "get_order_detail", Method: "GET", Description: "Fetch detailed Shopee order information including purchased items, quantities, buyer, and totals.", Tags: []string{"sales", "order_details", "line_items", "revenue"}, Input: GetOrderDetailRequest{}, Output: GetOrderDetailResponse{}},
		{Name: "get_item_list", Method: "GET", Description: "List Shopee store products and catalog items by status or update time.", Tags: []string{"products", "catalog", "inventory", "sync"}, Input: GetItemListRequest{}, Output: GetItemListResponse{}},
		{Name: "get_item_base_info", Method: "GET", Description: "Get Shopee product details including name, SKU, category, description, and weight.", Tags: []string{"products", "catalog", "sku"}, Input: GetItemBaseInfoRequest{}, Output: GetItemBaseInfoResponse{}},
		{Name: "get_shop_info", Method: "GET", Description: "Retrieve Shopee store profile, status, and authorization metadata.", Tags: []string{"shop", "store"}, Input: GetShopInfoRequest{}, Output: GetShopInfoResponse{}},
		{Name: "get_escrow_detail", Method: "GET", Description: "Fetch Shopee order payment breakdown, escrow amount, commissions, fees, vouchers, and net income.", Tags: []string{"payment", "escrow", "revenue", "fees", "reconciliation"}, Input: GetEscrowDetailRequest{}, Output: GetEscrowDetailResponse{}},
		{Name: "get_tracking_number", Method: "GET", Description: "Get logistics shipping tracking number for a Shopee order.", Tags: []string{"logistics", "shipping", "tracking"}, Input: GetTrackingNumberRequest{}, Output: GetTrackingNumberResponse{}},
		{Name: "get_return_list", Method: "GET", Description: "List Shopee buyer return and refund requests with amounts and reasons.", Tags: []string{"returns", "refunds", "disputes"}, Input: GetReturnListRequest{}, Output: GetReturnListResponse{}},
		{Name: "add_item", Method: "POST", Description: "Create a new product listing in the Shopee store.", Tags: []string{"create", "product"}, Input: AddItemRequest{}, Output: AddItemResponse{}},
		{Name: "update_item", Method: "POST", Description: "Update an existing Shopee product listing's name, description, or status.", Tags: []string{"modify", "product"}, Input: UpdateItemRequest{}, Output: UpdateItemResponse{}},
		{Name: "update_stock", Method: "POST", Description: "Update inventory stock quantity for a Shopee product or variant.", Tags: []string{"inventory", "stock"}, Input: UpdateStockRequest{}, Output: UpdateStockResponse{}},
		{Name: "update_price", Method: "POST", Description: "Update selling price for a Shopee product or variant.", Tags: []string{"pricing", "price"}, Input: UpdatePriceRequest{}, Output: UpdatePriceResponse{}},
		{Name: "ship_order", Method: "POST", Description: "Arrange shipment and fulfill a Shopee order.", Tags: []string{"logistics", "fulfillment"}, Input: ShipOrderRequest{}, Output: ShipOrderResponse{}},
		{Name: "cancel_order", Method: "POST", Description: "Cancel a Shopee order.", Tags: []string{"cancel", "order"}, Input: CancelOrderRequest{}, Output: CancelOrderResponse{}},
		{Name: "handle_buyer_cancellation", Method: "POST", Description: "Accept or reject a buyer's order cancellation request.", Tags: []string{"cancel", "buyer"}, Input: HandleBuyerCancellationRequest{}, Output: HandleBuyerCancellationResponse{}},
		{Name: "delete_item", Method: "POST", Description: "Delete a discontinued product from the Shopee store.", Tags: []string{"delete", "product"}, Input: DeleteItemRequest{}, Output: DeleteItemResponse{}},
		{Name: "get_category", Method: "GET", Description: "List Shopee product categories.", Tags: []string{"category", "catalog"}, Input: GetCategoryRequest{}, Output: GetCategoryResponse{}},
		{Name: "get_model_list", Method: "GET", Description: "List product variants and models with SKUs, prices, and stock.", Tags: []string{"variants", "models", "sku"}, Input: GetModelListRequest{}, Output: GetModelListResponse{}},
		{Name: "add_model", Method: "POST", Description: "Add new variants or models to a Shopee product.", Tags: []string{"variants", "create"}, Input: AddModelRequest{}, Output: AddModelResponse{}},
		{Name: "update_model", Method: "POST", Description: "Update variant or model SKUs on a Shopee product.", Tags: []string{"variants", "modify"}, Input: UpdateModelRequest{}, Output: UpdateModelResponse{}},
		{Name: "add_discount", Method: "POST", Description: "Create a new discount promotion campaign on Shopee.", Tags: []string{"promotion", "discount"}, Input: AddDiscountRequest{}, Output: AddDiscountResponse{}},
		{Name: "add_discount_item", Method: "POST", Description: "Add products to a Shopee discount promotion.", Tags: []string{"promotion", "discount"}, Input: AddDiscountItemRequest{}, Output: AddDiscountItemResponse{}},
		{Name: "update_discount_item", Method: "POST", Description: "Update discounted prices or purchase limits in a promotion.", Tags: []string{"promotion", "discount"}, Input: UpdateDiscountItemRequest{}, Output: UpdateDiscountItemResponse{}},
		{Name: "get_discount_list", Method: "GET", Description: "List Shopee discount promotions and their schedules.", Tags: []string{"promotion", "discount"}, Input: GetDiscountListRequest{}, Output: GetDiscountListResponse{}},
		{Name: "add_voucher", Method: "POST", Description: "Create a new shop voucher on Shopee.", Tags: []string{"promotion", "voucher"}, Input: AddVoucherRequest{}, Output: AddVoucherResponse{}},
		{Name: "update_voucher", Method: "POST", Description: "Update an existing Shopee shop voucher.", Tags: []string{"promotion", "voucher"}, Input: UpdateVoucherRequest{}, Output: UpdateVoucherResponse{}},
		{Name: "get_voucher_list", Method: "GET", Description: "List Shopee shop vouchers and their statuses.", Tags: []string{"promotion", "voucher"}, Input: GetVoucherListRequest{}, Output: GetVoucherListResponse{}},
		{Name: "confirm_return", Method: "POST", Description: "Approve and confirm a buyer return or refund request.", Tags: []string{"returns", "refunds"}, Input: ConfirmReturnRequest{}, Output: ConfirmReturnResponse{}},
		{Name: "dispute_return", Method: "POST", Description: "Submit a dispute against a buyer return or refund request.", Tags: []string{"returns", "disputes"}, Input: DisputeReturnRequest{}, Output: DisputeReturnResponse{}},
		{Name: "upload_image", Method: "POST", Description: "Upload an image to Shopee Media Space.", Tags: []string{"media", "image"}, Input: UploadImageRequest{}, Output: UploadImageResponse{}},
		{Name: "get_conversation_list", Method: "GET", Description: "List Shopee seller chat conversations with buyers.", Tags: []string{"chat", "messages"}, Input: GetConversationListRequest{}, Output: GetConversationListResponse{}},
		{Name: "send_message", Method: "POST", Description: "Send a chat message to a buyer on Shopee.", Tags: []string{"chat", "messages"}, Input: SendMessageRequest{}, Output: SendMessageResponse{}},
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
