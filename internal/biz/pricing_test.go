package biz

import (
	"math"
	"testing"
)

func line(price int64, quantity int32) CartItem {
	return CartItem{Product: Product{PriceCents: price}, Quantity: quantity}
}

func TestCalculateTotalsShippingAndCoupon(t *testing.T) {
	tests := []struct {
		name                                string
		lines                               []CartItem
		coupon                              string
		subtotal, shipping, discount, total int64
	}{
		{name: "empty", lines: []CartItem{}},
		{name: "paid shipping", lines: []CartItem{line(5000, 1)}, subtotal: 5000, shipping: 1200, total: 6200},
		{name: "coupon and shipping", lines: []CartItem{line(9999, 1)}, coupon: "welcome10", subtotal: 9999, shipping: 1200, discount: 999, total: 10200},
		{name: "free shipping", lines: []CartItem{line(19900, 1)}, coupon: "WELCOME10", subtotal: 19900, discount: 1990, total: 17910},
		{name: "coupon cap", lines: []CartItem{line(10000, 5)}, coupon: "WELCOME10", subtotal: 50000, discount: 3000, total: 47000},
		{name: "below coupon threshold", lines: []CartItem{line(9900, 1)}, coupon: "WELCOME10", subtotal: 9900, shipping: 1200, discount: 990, total: 10110},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			subtotal, shipping, discount, total, err := CalculateTotals(test.lines, test.coupon)
			if err != nil {
				t.Fatalf("CalculateTotals() error = %v", err)
			}
			if subtotal != test.subtotal || shipping != test.shipping || discount != test.discount || total != test.total {
				t.Fatalf("got (%d,%d,%d,%d), want (%d,%d,%d,%d)", subtotal, shipping, discount, total, test.subtotal, test.shipping, test.discount, test.total)
			}
		})
	}
	if _, _, _, _, err := CalculateTotals([]CartItem{line(10000, 1)}, "UNKNOWN"); err == nil {
		t.Fatal("unknown coupon must be rejected")
	}
	if _, err := MoneyLine(math.MaxInt64, 2); err == nil {
		t.Fatal("money overflow must be rejected")
	}
	if _, _, _, _, err := CalculateTotals([]CartItem{line(math.MaxInt64, 1), line(1, 1)}, ""); err == nil {
		t.Fatal("subtotal overflow must be rejected")
	}
}

func TestOrderStateMachine(t *testing.T) {
	valid := [][2]string{{OrderPending, OrderPaid}, {OrderPending, OrderCancelled}, {OrderPaid, OrderProcessing}, {OrderProcessing, OrderShipped}, {OrderShipped, OrderCompleted}}
	for _, transition := range valid {
		if !ValidTransition(transition[0], transition[1]) {
			t.Errorf("%s -> %s should be valid", transition[0], transition[1])
		}
	}
	invalid := [][2]string{{OrderPending, OrderProcessing}, {OrderPaid, OrderPending}, {OrderPaid, OrderCancelled}, {OrderProcessing, OrderPaid}, {OrderCompleted, OrderShipped}, {OrderCancelled, OrderPending}, {OrderPaid, OrderPaid}}
	for _, transition := range invalid {
		if ValidTransition(transition[0], transition[1]) {
			t.Errorf("%s -> %s should be invalid", transition[0], transition[1])
		}
	}
}

func TestNormalizePage(t *testing.T) {
	page := NormalizePage(0, 0)
	if page.Page != 1 || page.PageSize != 12 {
		t.Fatalf("unexpected defaults: %+v", page)
	}
	page = NormalizePage(3, 1000)
	if page.PageSize != 100 || page.Offset() != 200 {
		t.Fatalf("unexpected bounded page: %+v offset=%d", page, page.Offset())
	}
}
