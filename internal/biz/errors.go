package biz

import (
	"fmt"

	kerrors "github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrInvalidCredentials = kerrors.Unauthorized("INVALID_CREDENTIALS", "email or password is incorrect")
	ErrUnauthorized       = kerrors.Unauthorized("UNAUTHORIZED", "authentication is required")
	ErrInactiveUser       = kerrors.Unauthorized("INACTIVE_USER", "user account is inactive")
	ErrForbidden          = kerrors.Forbidden("FORBIDDEN", "administrator role is required")
	ErrEmailExists        = kerrors.New(409, "EMAIL_EXISTS", "email is already registered")
	ErrTooManyAttempts    = kerrors.New(429, "TOO_MANY_ATTEMPTS", "too many login attempts; try again later")
	ErrUserNotFound       = kerrors.NotFound("USER_NOT_FOUND", "user not found")
	ErrProductNotFound    = kerrors.NotFound("PRODUCT_NOT_FOUND", "product not found")
	ErrAddressNotFound    = kerrors.NotFound("ADDRESS_NOT_FOUND", "address not found")
	ErrOrderNotFound      = kerrors.NotFound("ORDER_NOT_FOUND", "order not found")
	ErrCartEmpty          = kerrors.BadRequest("CART_EMPTY", "cart is empty")
	ErrInvalidTransition  = kerrors.New(409, "INVALID_ORDER_TRANSITION", "order status transition is not allowed")
	ErrSelfDisable        = kerrors.BadRequest("SELF_DISABLE", "administrators cannot deactivate themselves")
)

func InvalidInput(format string, args ...any) error {
	return kerrors.BadRequest("INVALID_INPUT", fmt.Sprintf(format, args...))
}

func InsufficientStock(name string) error {
	return kerrors.New(409, "INSUFFICIENT_STOCK", fmt.Sprintf("insufficient stock for %s", name))
}

func DuplicateProduct() error {
	return kerrors.New(409, "DUPLICATE_PRODUCT", "product sku or slug already exists")
}
