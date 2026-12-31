package biz

import (
	"context"
	"strings"
)

type OrderUsecase struct{ orders OrderRepo }

func NewOrderUsecase(orders OrderRepo) *OrderUsecase { return &OrderUsecase{orders: orders} }

func (uc *OrderUsecase) Checkout(ctx context.Context, userID int64, input CheckoutInput) (*Order, error) {
	if userID <= 0 || input.AddressID <= 0 {
		return nil, InvalidInput("addressId must be positive")
	}
	input.PaymentMethod = strings.ToUpper(strings.TrimSpace(input.PaymentMethod))
	input.CouponCode = strings.ToUpper(strings.TrimSpace(input.CouponCode))
	input.Remark = strings.TrimSpace(input.Remark)
	if input.PaymentMethod != PaymentMock && input.PaymentMethod != PaymentCOD {
		return nil, InvalidInput("paymentMethod must be MOCK or CASH_ON_DELIVERY")
	}
	if input.CouponCode != "" && input.CouponCode != "WELCOME10" {
		return nil, InvalidInput("unsupported coupon code")
	}
	if len([]rune(input.Remark)) > 500 {
		return nil, InvalidInput("remark must not exceed 500 characters")
	}
	return uc.orders.Checkout(ctx, userID, input)
}

func (uc *OrderUsecase) List(ctx context.Context, userID int64, page, pageSize int32) (*OrderList, error) {
	return uc.orders.ListForUser(ctx, userID, NormalizePage(page, pageSize))
}
func (uc *OrderUsecase) Get(ctx context.Context, userID, id int64) (*Order, error) {
	if id <= 0 {
		return nil, ErrOrderNotFound
	}
	return uc.orders.GetForUser(ctx, userID, id)
}
func (uc *OrderUsecase) Pay(ctx context.Context, userID, id int64) (*Order, error) {
	if id <= 0 {
		return nil, ErrOrderNotFound
	}
	return uc.orders.PayForUser(ctx, userID, id)
}
func (uc *OrderUsecase) Cancel(ctx context.Context, userID, id int64) (*Order, error) {
	if id <= 0 {
		return nil, ErrOrderNotFound
	}
	return uc.orders.CancelForUser(ctx, userID, id)
}
func (uc *OrderUsecase) AdminList(ctx context.Context, filter OrderFilter) (*OrderList, error) {
	filter.Pagination = NormalizePage(filter.Pagination.Page, filter.Pagination.PageSize)
	filter.Status = strings.ToUpper(strings.TrimSpace(filter.Status))
	if filter.Status != "" && !validOrderStatus(filter.Status) {
		return nil, InvalidInput("invalid order status")
	}
	return uc.orders.ListAdmin(ctx, filter)
}
func (uc *OrderUsecase) AdminGet(ctx context.Context, id int64) (*Order, error) {
	if id <= 0 {
		return nil, ErrOrderNotFound
	}
	return uc.orders.GetAdmin(ctx, id)
}
func (uc *OrderUsecase) AdminUpdateStatus(ctx context.Context, id int64, status string) (*Order, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if !validOrderStatus(status) {
		return nil, InvalidInput("invalid order status")
	}
	return uc.orders.UpdateStatus(ctx, id, status)
}

func validOrderStatus(status string) bool {
	switch status {
	case OrderPending, OrderPaid, OrderProcessing, OrderShipped, OrderCompleted, OrderCancelled:
		return true
	default:
		return false
	}
}
