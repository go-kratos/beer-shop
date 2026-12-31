package biz

import (
	"math"
	"strings"
)

const (
	freeShippingThreshold int64 = 19900
	standardShipping      int64 = 1200
	couponThreshold       int64 = 9900
	maxCouponDiscount     int64 = 3000
)

func MoneyLine(unitPriceCents int64, quantity int32) (int64, error) {
	if unitPriceCents < 0 || quantity < 0 {
		return 0, InvalidInput("price and quantity must not be negative")
	}
	if quantity > 0 && unitPriceCents > math.MaxInt64/int64(quantity) {
		return 0, InvalidInput("order amount is too large")
	}
	return unitPriceCents * int64(quantity), nil
}

func CalculateTotals(lines []CartItem, couponCode string) (subtotal, shipping, discount, total int64, err error) {
	for _, line := range lines {
		value, lineErr := MoneyLine(line.Product.PriceCents, line.Quantity)
		if lineErr != nil {
			return 0, 0, 0, 0, lineErr
		}
		if subtotal > math.MaxInt64-value {
			return 0, 0, 0, 0, InvalidInput("order amount is too large")
		}
		subtotal += value
	}
	if len(lines) > 0 {
		shipping = standardShipping
		if subtotal >= freeShippingThreshold {
			shipping = 0
		}
	}
	code := strings.ToUpper(strings.TrimSpace(couponCode))
	if code != "" && code != "WELCOME10" {
		return 0, 0, 0, 0, InvalidInput("unsupported coupon code")
	}
	if code == "WELCOME10" && subtotal >= couponThreshold {
		discount = subtotal / 10
		if discount > maxCouponDiscount {
			discount = maxCouponDiscount
		}
	}
	if subtotal > math.MaxInt64-shipping {
		return 0, 0, 0, 0, InvalidInput("order amount is too large")
	}
	total = subtotal + shipping - discount
	return subtotal, shipping, discount, total, nil
}

func ValidTransition(from, to string) bool {
	switch from {
	case OrderPending:
		return to == OrderPaid || to == OrderCancelled
	case OrderPaid:
		return to == OrderProcessing
	case OrderProcessing:
		return to == OrderShipped
	case OrderShipped:
		return to == OrderCompleted
	default:
		return false
	}
}
