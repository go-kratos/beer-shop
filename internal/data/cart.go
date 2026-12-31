package data

import (
	"context"
	"errors"

	"github.com/go-kratos/beer-shop/internal/biz"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CartRepo struct{ data *Data }

func NewCartRepo(data *Data) biz.CartRepo { return &CartRepo{data: data} }

func (r *CartRepo) Get(ctx context.Context, userID int64) (*biz.Cart, error) {
	var rows []CartItemPO
	if err := r.data.db.WithContext(ctx).Preload("Product").Where("user_id = ?", userID).Order("product_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	cart := &biz.Cart{Items: make([]biz.CartItem, 0, len(rows))}
	for _, row := range rows {
		lineTotal, err := biz.MoneyLine(row.Product.PriceCents, row.Quantity)
		if err != nil {
			return nil, err
		}
		cart.Items = append(cart.Items, biz.CartItem{ProductID: row.ProductID, Product: *productToDomain(&row.Product), Quantity: row.Quantity, LineTotalCents: lineTotal})
		cart.ItemCount += row.Quantity
	}
	var err error
	cart.SubtotalCents, cart.ShippingCents, cart.DiscountCents, cart.TotalCents, err = biz.CalculateTotals(cart.Items, "")
	return cart, err
}

func lockActiveProduct(tx *gorm.DB, id int64) (*ProductPO, error) {
	var product ProductPO
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ?", id, biz.ProductActive).First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrProductNotFound
	}
	return &product, err
}

func (r *CartRepo) Add(ctx context.Context, userID, productID int64, quantity int32) error {
	return r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		product, err := lockActiveProduct(tx, productID)
		if err != nil {
			return err
		}
		var item CartItemPO
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND product_id = ?", userID, productID).First(&item).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if product.Stock < quantity {
				return biz.InsufficientStock(product.Name)
			}
			return tx.Create(&CartItemPO{UserID: userID, ProductID: productID, Quantity: quantity}).Error
		}
		if err != nil {
			return err
		}
		if item.Quantity > 99-quantity {
			return biz.InvalidInput("cart item quantity must not exceed 99")
		}
		newQuantity := item.Quantity + quantity
		if product.Stock < newQuantity {
			return biz.InsufficientStock(product.Name)
		}
		return tx.Model(&CartItemPO{}).Where("id = ?", item.ID).Update("quantity", newQuantity).Error
	})
}

func (r *CartRepo) Set(ctx context.Context, userID, productID int64, quantity int32) error {
	if quantity == 0 {
		return r.Delete(ctx, userID, productID)
	}
	return r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		product, err := lockActiveProduct(tx, productID)
		if err != nil {
			return err
		}
		if product.Stock < quantity {
			return biz.InsufficientStock(product.Name)
		}
		var item CartItemPO
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND product_id = ?", userID, productID).First(&item).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&CartItemPO{UserID: userID, ProductID: productID, Quantity: quantity}).Error
		}
		if err != nil {
			return err
		}
		return tx.Model(&CartItemPO{}).Where("id = ?", item.ID).Update("quantity", quantity).Error
	})
}
func (r *CartRepo) Delete(ctx context.Context, userID, productID int64) error {
	return r.data.db.WithContext(ctx).Where("user_id = ? AND product_id = ?", userID, productID).Delete(&CartItemPO{}).Error
}
func (r *CartRepo) Clear(ctx context.Context, userID int64) error {
	return r.data.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&CartItemPO{}).Error
}
