package biz

import "context"

type UserRepo interface {
	Create(context.Context, *User) error
	GetByEmail(context.Context, string) (*User, error)
	GetByID(context.Context, int64) (*User, error)
	List(context.Context, Pagination, string) (*UserList, error)
	SetActive(context.Context, int64, bool) (*User, error)
}

type ProductRepo interface {
	List(context.Context, ProductFilter) (*ProductList, error)
	GetActive(context.Context, int64) (*Product, error)
	GetAdmin(context.Context, int64) (*Product, error)
	Styles(context.Context) ([]string, error)
	Create(context.Context, *Product) error
	Update(context.Context, *Product) error
	Archive(context.Context, int64) error
}

type CartRepo interface {
	Get(context.Context, int64) (*Cart, error)
	Add(context.Context, int64, int64, int32) error
	Set(context.Context, int64, int64, int32) error
	Delete(context.Context, int64, int64) error
	Clear(context.Context, int64) error
}

type AddressRepo interface {
	List(context.Context, int64) ([]Address, error)
	Create(context.Context, int64, *Address) error
	Update(context.Context, int64, *Address) error
	Delete(context.Context, int64, int64) error
	SetDefault(context.Context, int64, int64) (*Address, error)
}

type OrderRepo interface {
	Checkout(context.Context, int64, CheckoutInput) (*Order, error)
	ListForUser(context.Context, int64, Pagination) (*OrderList, error)
	ListAdmin(context.Context, OrderFilter) (*OrderList, error)
	GetForUser(context.Context, int64, int64) (*Order, error)
	GetAdmin(context.Context, int64) (*Order, error)
	PayForUser(context.Context, int64, int64) (*Order, error)
	CancelForUser(context.Context, int64, int64) (*Order, error)
	UpdateStatus(context.Context, int64, string) (*Order, error)
}

type DashboardRepo interface {
	Dashboard(context.Context) (*Dashboard, error)
}

type LoginLimiter interface {
	Allow(context.Context, string) (bool, error)
}
