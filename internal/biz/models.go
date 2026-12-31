package biz

import "time"

const (
	RoleCustomer = "CUSTOMER"
	RoleAdmin    = "ADMIN"

	ProductActive   = "ACTIVE"
	ProductDraft    = "DRAFT"
	ProductArchived = "ARCHIVED"

	OrderPending    = "PENDING_PAYMENT"
	OrderPaid       = "PAID"
	OrderProcessing = "PROCESSING"
	OrderShipped    = "SHIPPED"
	OrderCompleted  = "COMPLETED"
	OrderCancelled  = "CANCELLED"

	PaymentUnpaid   = "UNPAID"
	PaymentPaid     = "PAID"
	PaymentRefunded = "REFUNDED"

	PaymentMock = "MOCK"
	PaymentCOD  = "CASH_ON_DELIVERY"
)

type Pagination struct {
	Page     int32
	PageSize int32
}

func NormalizePage(page, pageSize int32) Pagination {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 12
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return Pagination{Page: page, PageSize: pageSize}
}

func (p Pagination) Offset() int { return int((p.Page - 1) * p.PageSize) }

type User struct {
	ID           int64
	Email        string
	Name         string
	Role         string
	Active       bool
	PasswordHash string
	CreatedAt    time.Time
}

type Product struct {
	ID                  int64
	SKU                 string
	Name                string
	Slug                string
	Subtitle            string
	Description         string
	Story               string
	Style               string
	Origin              string
	ABV                 float64
	IBU                 int32
	VolumeML            int32
	PriceCents          int64
	CompareAtPriceCents int64
	Stock               int32
	ImageURL            string
	GalleryURLs         []string
	Featured            bool
	Status              string
	Rating              float64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type ProductInput struct {
	SKU                 string
	Name                string
	Slug                string
	Subtitle            string
	Description         string
	Story               string
	Style               string
	Origin              string
	ABV                 float64
	IBU                 int32
	VolumeML            int32
	PriceCents          int64
	CompareAtPriceCents int64
	Stock               int32
	ImageURL            string
	GalleryURLs         []string
	Featured            bool
	Status              string
	Rating              float64
}

type ProductFilter struct {
	Pagination      Pagination
	Search          string
	Style           string
	Sort            string
	Featured        *bool
	IncludeInactive bool
}

type ProductList struct {
	Items      []Product
	Total      int64
	Pagination Pagination
}

type CartItem struct {
	ProductID      int64
	Product        Product
	Quantity       int32
	LineTotalCents int64
}

type Cart struct {
	Items         []CartItem
	ItemCount     int32
	SubtotalCents int64
	ShippingCents int64
	DiscountCents int64
	TotalCents    int64
}

type Address struct {
	ID         int64
	Recipient  string
	Phone      string
	Province   string
	City       string
	Detail     string
	PostalCode string
	IsDefault  bool
}

type OrderItem struct {
	ProductID      int64
	SKU            string
	ProductName    string
	ImageURL       string
	UnitPriceCents int64
	Quantity       int32
	LineTotalCents int64
}

type Order struct {
	ID              int64
	OrderNo         string
	UserID          int64
	User            *User
	Items           []OrderItem
	Status          string
	PaymentStatus   string
	PaymentMethod   string
	SubtotalCents   int64
	ShippingCents   int64
	DiscountCents   int64
	TotalCents      int64
	ShippingAddress Address
	Remark          string
	CouponCode      string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	PaidAt          *time.Time
}

type CheckoutInput struct {
	AddressID     int64
	PaymentMethod string
	CouponCode    string
	Remark        string
}

type OrderFilter struct {
	Pagination Pagination
	Status     string
	Search     string
}

type OrderList struct {
	Items      []Order
	Total      int64
	Pagination Pagination
}

type UserList struct {
	Items      []User
	Total      int64
	Pagination Pagination
}

type SalesTrendEntry struct {
	Date         string
	RevenueCents int64
	Orders       int64
}

type TopProduct struct {
	ProductID    int64
	Name         string
	Quantity     int64
	RevenueCents int64
}

type Dashboard struct {
	TotalRevenueCents int64
	TotalOrders       int64
	TotalUsers        int64
	TotalProducts     int64
	PendingOrders     int64
	LowStockProducts  int64
	SalesTrend        []SalesTrendEntry
	RecentOrders      []Order
	TopProducts       []TopProduct
}
