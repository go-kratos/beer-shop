package service

import (
	"time"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
)

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

func toUser(user *biz.User) *v1.User {
	if user == nil {
		return nil
	}
	return &v1.User{Id: user.ID, Email: user.Email, Name: user.Name, Role: user.Role, Active: user.Active, CreatedAt: formatTime(user.CreatedAt)}
}
func toProduct(product *biz.Product) *v1.Product {
	if product == nil {
		return nil
	}
	gallery := append([]string{}, product.GalleryURLs...)
	return &v1.Product{Id: product.ID, Sku: product.SKU, Name: product.Name, Slug: product.Slug, Subtitle: product.Subtitle,
		Description: product.Description, Story: product.Story, Style: product.Style, Origin: product.Origin, Abv: product.ABV,
		Ibu: product.IBU, VolumeMl: product.VolumeML, PriceCents: product.PriceCents, CompareAtPriceCents: product.CompareAtPriceCents,
		Stock: product.Stock, ImageUrl: product.ImageURL, GalleryUrls: gallery, Featured: product.Featured, Status: product.Status,
		Rating: product.Rating, CreatedAt: formatTime(product.CreatedAt), UpdatedAt: formatTime(product.UpdatedAt)}
}
func toAddress(address *biz.Address) *v1.Address {
	if address == nil {
		return nil
	}
	return &v1.Address{Id: address.ID, Recipient: address.Recipient, Phone: address.Phone, Province: address.Province,
		City: address.City, Detail: address.Detail, PostalCode: address.PostalCode, IsDefault: address.IsDefault}
}
func toCart(cart *biz.Cart) *v1.Cart {
	items := make([]*v1.CartItem, 0, len(cart.Items))
	for _, item := range cart.Items {
		items = append(items, &v1.CartItem{ProductId: item.ProductID, Product: toProduct(&item.Product), Quantity: item.Quantity, LineTotalCents: item.LineTotalCents})
	}
	return &v1.Cart{Items: items, ItemCount: cart.ItemCount, SubtotalCents: cart.SubtotalCents,
		ShippingCents: cart.ShippingCents, DiscountCents: cart.DiscountCents, TotalCents: cart.TotalCents}
}
func toOrder(order *biz.Order) *v1.Order {
	if order == nil {
		return nil
	}
	items := make([]*v1.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, &v1.OrderItem{ProductId: item.ProductID, Sku: item.SKU, ProductName: item.ProductName,
			ImageUrl: item.ImageURL, UnitPriceCents: item.UnitPriceCents, Quantity: item.Quantity, LineTotalCents: item.LineTotalCents})
	}
	result := &v1.Order{Id: order.ID, OrderNo: order.OrderNo, UserId: order.UserID, User: toUser(order.User), Items: items,
		Status: order.Status, PaymentStatus: order.PaymentStatus, PaymentMethod: order.PaymentMethod,
		SubtotalCents: order.SubtotalCents, ShippingCents: order.ShippingCents, DiscountCents: order.DiscountCents,
		TotalCents: order.TotalCents, ShippingAddress: toAddress(&order.ShippingAddress), Remark: order.Remark,
		CouponCode: order.CouponCode, CreatedAt: formatTime(order.CreatedAt), UpdatedAt: formatTime(order.UpdatedAt)}
	if order.PaidAt != nil {
		paidAt := formatTime(*order.PaidAt)
		result.PaidAt = &paidAt
	}
	return result
}
func toDashboard(dashboard *biz.Dashboard) *v1.Dashboard {
	trend := make([]*v1.SalesTrendEntry, 0, len(dashboard.SalesTrend))
	for _, entry := range dashboard.SalesTrend {
		trend = append(trend, &v1.SalesTrendEntry{Date: entry.Date, RevenueCents: entry.RevenueCents, Orders: entry.Orders})
	}
	recent := make([]*v1.Order, 0, len(dashboard.RecentOrders))
	for i := range dashboard.RecentOrders {
		recent = append(recent, toOrder(&dashboard.RecentOrders[i]))
	}
	top := make([]*v1.TopProduct, 0, len(dashboard.TopProducts))
	for _, product := range dashboard.TopProducts {
		top = append(top, &v1.TopProduct{ProductId: product.ProductID, Name: product.Name, Quantity: product.Quantity, RevenueCents: product.RevenueCents})
	}
	return &v1.Dashboard{TotalRevenueCents: dashboard.TotalRevenueCents, TotalOrders: dashboard.TotalOrders,
		TotalUsers: dashboard.TotalUsers, TotalProducts: dashboard.TotalProducts, PendingOrders: dashboard.PendingOrders,
		LowStockProducts: dashboard.LowStockProducts, SalesTrend: trend, RecentOrders: recent, TopProducts: top}
}

func productInputFromCreate(request *v1.CreateProductRequest) biz.ProductInput {
	return biz.ProductInput{SKU: request.Sku, Name: request.Name, Slug: request.Slug, Subtitle: request.Subtitle,
		Description: request.Description, Story: request.Story, Style: request.Style, Origin: request.Origin,
		ABV: request.Abv, IBU: request.Ibu, VolumeML: request.VolumeMl, PriceCents: request.PriceCents,
		CompareAtPriceCents: request.CompareAtPriceCents, Stock: request.Stock, ImageURL: request.ImageUrl,
		GalleryURLs: append([]string{}, request.GalleryUrls...), Featured: request.Featured, Status: request.Status, Rating: request.Rating}
}
func productInputFromUpdate(request *v1.UpdateProductRequest) biz.ProductInput {
	return biz.ProductInput{SKU: request.Sku, Name: request.Name, Slug: request.Slug, Subtitle: request.Subtitle,
		Description: request.Description, Story: request.Story, Style: request.Style, Origin: request.Origin,
		ABV: request.Abv, IBU: request.Ibu, VolumeML: request.VolumeMl, PriceCents: request.PriceCents,
		CompareAtPriceCents: request.CompareAtPriceCents, Stock: request.Stock, ImageURL: request.ImageUrl,
		GalleryURLs: append([]string{}, request.GalleryUrls...), Featured: request.Featured, Status: request.Status, Rating: request.Rating}
}
