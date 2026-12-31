package data

import (
	"encoding/json"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"gorm.io/gorm"
)

type UserPO struct {
	ID           int64  `gorm:"primaryKey"`
	Email        string `gorm:"size:254;uniqueIndex;not null"`
	Name         string `gorm:"size:80;not null"`
	Role         string `gorm:"size:16;index;not null"`
	Active       bool   `gorm:"not null"`
	PasswordHash string `gorm:"size:100;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (UserPO) TableName() string { return "users" }

type ProductPO struct {
	ID                  int64  `gorm:"primaryKey"`
	SKU                 string `gorm:"size:80;uniqueIndex;not null"`
	Name                string `gorm:"size:200;index;not null"`
	Slug                string `gorm:"size:120;uniqueIndex;not null"`
	Subtitle            string `gorm:"size:300"`
	Description         string `gorm:"type:text"`
	Story               string `gorm:"type:text"`
	Style               string `gorm:"size:100;index"`
	Origin              string `gorm:"size:200"`
	ABV                 float64
	IBU                 int32
	VolumeML            int32
	PriceCents          int64  `gorm:"not null"`
	CompareAtPriceCents int64  `gorm:"not null"`
	Stock               int32  `gorm:"not null"`
	ImageURL            string `gorm:"type:text"`
	GalleryJSON         string `gorm:"type:text"`
	Featured            bool   `gorm:"index"`
	Status              string `gorm:"size:16;index;not null"`
	Rating              float64
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           gorm.DeletedAt `gorm:"index"`
}

func (ProductPO) TableName() string { return "products" }

type CartItemPO struct {
	ID        int64     `gorm:"primaryKey"`
	UserID    int64     `gorm:"uniqueIndex:idx_cart_user_product;index;not null"`
	ProductID int64     `gorm:"uniqueIndex:idx_cart_user_product;not null"`
	Quantity  int32     `gorm:"not null"`
	Product   ProductPO `gorm:"foreignKey:ProductID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (CartItemPO) TableName() string { return "cart_items" }

type AddressPO struct {
	ID         int64  `gorm:"primaryKey"`
	UserID     int64  `gorm:"index:idx_addresses_user;not null"`
	Recipient  string `gorm:"size:80;not null"`
	Phone      string `gorm:"size:32;not null"`
	Province   string `gorm:"size:100;not null"`
	City       string `gorm:"size:100;not null"`
	Detail     string `gorm:"size:300;not null"`
	PostalCode string `gorm:"size:16"`
	IsDefault  bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (AddressPO) TableName() string { return "addresses" }

type OrderPO struct {
	ID              int64         `gorm:"primaryKey"`
	OrderNo         string        `gorm:"size:40;uniqueIndex;not null"`
	UserID          int64         `gorm:"index;not null"`
	User            UserPO        `gorm:"foreignKey:UserID"`
	Status          string        `gorm:"size:24;index;not null"`
	PaymentStatus   string        `gorm:"size:16;not null"`
	PaymentMethod   string        `gorm:"size:24;not null"`
	SubtotalCents   int64         `gorm:"not null"`
	ShippingCents   int64         `gorm:"not null"`
	DiscountCents   int64         `gorm:"not null"`
	TotalCents      int64         `gorm:"not null"`
	AddressSnapshot string        `gorm:"type:text;not null"`
	Remark          string        `gorm:"size:500"`
	CouponCode      string        `gorm:"size:32"`
	Items           []OrderItemPO `gorm:"foreignKey:OrderID"`
	CreatedAt       time.Time     `gorm:"index"`
	UpdatedAt       time.Time
	PaidAt          *time.Time
}

func (OrderPO) TableName() string { return "orders" }

type OrderItemPO struct {
	ID             int64  `gorm:"primaryKey"`
	OrderID        int64  `gorm:"index;not null"`
	ProductID      int64  `gorm:"index;not null"`
	SKU            string `gorm:"size:80;not null"`
	ProductName    string `gorm:"size:200;not null"`
	ImageURL       string `gorm:"type:text"`
	UnitPriceCents int64  `gorm:"not null"`
	Quantity       int32  `gorm:"not null"`
	LineTotalCents int64  `gorm:"not null"`
}

func (OrderItemPO) TableName() string { return "order_items" }

func userToDomain(po *UserPO) *biz.User {
	if po == nil {
		return nil
	}
	return &biz.User{ID: po.ID, Email: po.Email, Name: po.Name, Role: po.Role, Active: po.Active,
		PasswordHash: po.PasswordHash, CreatedAt: po.CreatedAt}
}

func productToDomain(po *ProductPO) *biz.Product {
	if po == nil {
		return nil
	}
	gallery := []string{}
	_ = json.Unmarshal([]byte(po.GalleryJSON), &gallery)
	if gallery == nil {
		gallery = []string{}
	}
	return &biz.Product{ID: po.ID, SKU: po.SKU, Name: po.Name, Slug: po.Slug, Subtitle: po.Subtitle,
		Description: po.Description, Story: po.Story, Style: po.Style, Origin: po.Origin, ABV: po.ABV,
		IBU: po.IBU, VolumeML: po.VolumeML, PriceCents: po.PriceCents, CompareAtPriceCents: po.CompareAtPriceCents,
		Stock: po.Stock, ImageURL: po.ImageURL, GalleryURLs: gallery, Featured: po.Featured, Status: po.Status,
		Rating: po.Rating, CreatedAt: po.CreatedAt, UpdatedAt: po.UpdatedAt}
}

func productFromDomain(product *biz.Product) *ProductPO {
	gallery, _ := json.Marshal(product.GalleryURLs)
	return &ProductPO{ID: product.ID, SKU: product.SKU, Name: product.Name, Slug: product.Slug,
		Subtitle: product.Subtitle, Description: product.Description, Story: product.Story, Style: product.Style,
		Origin: product.Origin, ABV: product.ABV, IBU: product.IBU, VolumeML: product.VolumeML,
		PriceCents: product.PriceCents, CompareAtPriceCents: product.CompareAtPriceCents, Stock: product.Stock,
		ImageURL: product.ImageURL, GalleryJSON: string(gallery), Featured: product.Featured, Status: product.Status,
		Rating: product.Rating}
}

func addressToDomain(po *AddressPO) *biz.Address {
	if po == nil {
		return nil
	}
	return &biz.Address{ID: po.ID, Recipient: po.Recipient, Phone: po.Phone, Province: po.Province,
		City: po.City, Detail: po.Detail, PostalCode: po.PostalCode, IsDefault: po.IsDefault}
}

func orderToDomain(po *OrderPO) (*biz.Order, error) {
	address := biz.Address{}
	if err := json.Unmarshal([]byte(po.AddressSnapshot), &address); err != nil {
		return nil, err
	}
	items := make([]biz.OrderItem, 0, len(po.Items))
	for _, item := range po.Items {
		items = append(items, biz.OrderItem{ProductID: item.ProductID, SKU: item.SKU, ProductName: item.ProductName,
			ImageURL: item.ImageURL, UnitPriceCents: item.UnitPriceCents, Quantity: item.Quantity, LineTotalCents: item.LineTotalCents})
	}
	order := &biz.Order{ID: po.ID, OrderNo: po.OrderNo, UserID: po.UserID, Items: items, Status: po.Status,
		PaymentStatus: po.PaymentStatus, PaymentMethod: po.PaymentMethod, SubtotalCents: po.SubtotalCents,
		ShippingCents: po.ShippingCents, DiscountCents: po.DiscountCents, TotalCents: po.TotalCents,
		ShippingAddress: address, Remark: po.Remark, CouponCode: po.CouponCode, CreatedAt: po.CreatedAt,
		UpdatedAt: po.UpdatedAt, PaidAt: po.PaidAt}
	if po.User.ID != 0 {
		order.User = userToDomain(&po.User)
		order.User.PasswordHash = ""
	}
	return order, nil
}
