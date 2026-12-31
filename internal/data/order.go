package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepo struct{ data *Data }

func NewOrderRepo(data *Data) biz.OrderRepo         { return &OrderRepo{data: data} }
func NewDashboardRepo(data *Data) biz.DashboardRepo { return &OrderRepo{data: data} }

func newOrderNo(now time.Time) string {
	random := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:16]
	return "BS" + now.UTC().Format("20060102") + random
}

func getOrderTx(tx *gorm.DB, id int64, withUser bool) (*biz.Order, error) {
	query := tx.Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("order_items.id ASC") })
	if withUser {
		query = query.Preload("User")
	}
	var po OrderPO
	err := query.First(&po, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return orderToDomain(&po)
}

func (r *OrderRepo) Checkout(ctx context.Context, userID int64, input biz.CheckoutInput) (result *biz.Order, err error) {
	var changed []int64
	err = r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var address AddressPO
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", input.AddressID, userID).First(&address).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return biz.ErrAddressNotFound
		} else if err != nil {
			return err
		}
		var cartRows []CartItemPO
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).Order("product_id ASC").Find(&cartRows).Error; err != nil {
			return err
		}
		if len(cartRows) == 0 {
			return biz.ErrCartEmpty
		}
		lines := make([]biz.CartItem, 0, len(cartRows))
		products := make([]ProductPO, 0, len(cartRows))
		for _, row := range cartRows {
			if row.Quantity < 1 || row.Quantity > 99 {
				return biz.InvalidInput("cart item quantity must be 1-99")
			}
			product, lockErr := lockActiveProduct(tx, row.ProductID)
			if lockErr != nil {
				return lockErr
			}
			if product.Stock < row.Quantity {
				return biz.InsufficientStock(product.Name)
			}
			products = append(products, *product)
			lines = append(lines, biz.CartItem{ProductID: row.ProductID, Product: *productToDomain(product), Quantity: row.Quantity})
		}
		subtotal, shipping, discount, total, totalsErr := biz.CalculateTotals(lines, input.CouponCode)
		if totalsErr != nil {
			return totalsErr
		}
		addressJSON, marshalErr := json.Marshal(addressToDomain(&address))
		if marshalErr != nil {
			return marshalErr
		}
		status := biz.OrderPending
		if input.PaymentMethod == biz.PaymentCOD {
			status = biz.OrderProcessing
		}
		order := &OrderPO{OrderNo: newOrderNo(time.Now()), UserID: userID, Status: status, PaymentStatus: biz.PaymentUnpaid,
			PaymentMethod: input.PaymentMethod, SubtotalCents: subtotal, ShippingCents: shipping, DiscountCents: discount,
			TotalCents: total, AddressSnapshot: string(addressJSON), Remark: input.Remark, CouponCode: input.CouponCode}
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for i, row := range cartRows {
			product := &products[i]
			update := tx.Model(&ProductPO{}).Where("id = ? AND stock >= ? AND status = ?", product.ID, row.Quantity, biz.ProductActive).
				Update("stock", gorm.Expr("stock - ?", row.Quantity))
			if update.Error != nil {
				return update.Error
			}
			if update.RowsAffected != 1 {
				return biz.InsufficientStock(product.Name)
			}
			lineTotal, _ := biz.MoneyLine(product.PriceCents, row.Quantity)
			item := &OrderItemPO{OrderID: order.ID, ProductID: product.ID, SKU: product.SKU, ProductName: product.Name,
				ImageURL: product.ImageURL, UnitPriceCents: product.PriceCents, Quantity: row.Quantity, LineTotalCents: lineTotal}
			if createErr := tx.Create(item).Error; createErr != nil {
				return createErr
			}
			changed = append(changed, product.ID)
		}
		if err := tx.Where("user_id = ?", userID).Delete(&CartItemPO{}).Error; err != nil {
			return err
		}
		result, err = getOrderTx(tx, order.ID, false)
		return err
	})
	if err != nil {
		return nil, err
	}
	r.data.invalidateProduct(ctx, changed...)
	return result, nil
}

func (r *OrderRepo) ListForUser(ctx context.Context, userID int64, page biz.Pagination) (*biz.OrderList, error) {
	return r.list(ctx, page, r.data.db.WithContext(ctx).Where("orders.user_id = ?", userID), false)
}
func (r *OrderRepo) ListAdmin(ctx context.Context, filter biz.OrderFilter) (*biz.OrderList, error) {
	query := r.data.db.WithContext(ctx)
	if filter.Status != "" {
		query = query.Where("orders.status = ?", filter.Status)
	}
	if filter.Search != "" {
		like := fmt.Sprintf("%%%s%%", strings.ToLower(strings.TrimSpace(filter.Search)))
		query = query.Joins("LEFT JOIN users ON users.id = orders.user_id").
			Where("LOWER(orders.order_no) LIKE ? OR LOWER(users.email) LIKE ? OR LOWER(users.name) LIKE ?", like, like, like)
	}
	return r.list(ctx, filter.Pagination, query, true)
}
func (r *OrderRepo) list(ctx context.Context, page biz.Pagination, query *gorm.DB, withUser bool) (*biz.OrderList, error) {
	var total int64
	if err := query.Model(&OrderPO{}).Count(&total).Error; err != nil {
		return nil, err
	}
	find := query.Model(&OrderPO{}).Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("order_items.id ASC") })
	if withUser {
		find = find.Preload("User")
	}
	var rows []OrderPO
	if err := find.Order("orders.created_at DESC, orders.id DESC").Offset(page.Offset()).Limit(int(page.PageSize)).Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]biz.Order, 0, len(rows))
	for i := range rows {
		order, err := orderToDomain(&rows[i])
		if err != nil {
			return nil, err
		}
		items = append(items, *order)
	}
	return &biz.OrderList{Items: items, Total: total, Pagination: page}, nil
}
func (r *OrderRepo) GetForUser(ctx context.Context, userID, id int64) (*biz.Order, error) {
	var po OrderPO
	err := r.data.db.WithContext(ctx).Preload("Items").Where("id = ? AND user_id = ?", id, userID).First(&po).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return orderToDomain(&po)
}
func (r *OrderRepo) GetAdmin(ctx context.Context, id int64) (*biz.Order, error) {
	return getOrderTx(r.data.db.WithContext(ctx), id, true)
}

func lockOrder(tx *gorm.DB, id int64) (*OrderPO, error) {
	var order OrderPO
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&order, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrOrderNotFound
	}
	return &order, err
}

func (r *OrderRepo) PayForUser(ctx context.Context, userID, id int64) (result *biz.Order, err error) {
	err = r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		order, lockErr := lockOrder(tx, id)
		if lockErr != nil {
			return lockErr
		}
		if order.UserID != userID {
			return biz.ErrOrderNotFound
		}
		if order.Status != biz.OrderPending || order.PaymentMethod != biz.PaymentMock {
			return biz.ErrInvalidTransition
		}
		now := time.Now()
		update := tx.Model(&OrderPO{}).Where("id = ? AND status = ?", id, biz.OrderPending).
			Updates(map[string]any{"status": biz.OrderPaid, "payment_status": biz.PaymentPaid, "paid_at": &now, "updated_at": now})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return biz.ErrInvalidTransition
		}
		result, err = getOrderTx(tx, id, false)
		return err
	})
	return result, err
}

func restoreOrderStock(tx *gorm.DB, order *OrderPO) error {
	for _, item := range order.Items {
		var product ProductPO
		if err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, item.ProductID).Error; err != nil {
			return err
		}
		if product.Stock > math.MaxInt32-item.Quantity {
			return biz.InvalidInput("stock overflow while cancelling order")
		}
		if err := tx.Unscoped().Model(&ProductPO{}).Where("id = ?", product.ID).Update("stock", product.Stock+item.Quantity).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *OrderRepo) CancelForUser(ctx context.Context, userID, id int64) (result *biz.Order, err error) {
	var changed []int64
	err = r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		order, lockErr := lockOrder(tx, id)
		if lockErr != nil {
			return lockErr
		}
		if order.UserID != userID {
			return biz.ErrOrderNotFound
		}
		if order.Status != biz.OrderPending {
			return biz.ErrInvalidTransition
		}
		if err := restoreOrderStock(tx, order); err != nil {
			return err
		}
		now := time.Now()
		update := tx.Model(&OrderPO{}).Where("id = ? AND status = ?", id, biz.OrderPending).
			Updates(map[string]any{"status": biz.OrderCancelled, "updated_at": now})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return biz.ErrInvalidTransition
		}
		for _, item := range order.Items {
			changed = append(changed, item.ProductID)
		}
		result, err = getOrderTx(tx, id, false)
		return err
	})
	if err == nil {
		r.data.invalidateProduct(ctx, changed...)
	}
	return result, err
}

func (r *OrderRepo) UpdateStatus(ctx context.Context, id int64, target string) (result *biz.Order, err error) {
	var changed []int64
	err = r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		order, lockErr := lockOrder(tx, id)
		if lockErr != nil {
			return lockErr
		}
		if !biz.ValidTransition(order.Status, target) {
			return biz.ErrInvalidTransition
		}
		values := map[string]any{"status": target, "updated_at": time.Now()}
		if target == biz.OrderCancelled {
			if err := restoreOrderStock(tx, order); err != nil {
				return err
			}
			for _, item := range order.Items {
				changed = append(changed, item.ProductID)
			}
		}
		if target == biz.OrderPaid {
			now := time.Now()
			values["payment_status"] = biz.PaymentPaid
			values["paid_at"] = &now
		}
		update := tx.Model(&OrderPO{}).Where("id = ? AND status = ?", id, order.Status).Updates(values)
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return biz.ErrInvalidTransition
		}
		result, err = getOrderTx(tx, id, true)
		return err
	})
	if err == nil && len(changed) > 0 {
		r.data.invalidateProduct(ctx, changed...)
	}
	return result, err
}

func (r *OrderRepo) Dashboard(ctx context.Context) (*biz.Dashboard, error) {
	dashboard := &biz.Dashboard{SalesTrend: []biz.SalesTrendEntry{}, RecentOrders: []biz.Order{}, TopProducts: []biz.TopProduct{}}
	db := r.data.db.WithContext(ctx)
	if err := db.Model(&OrderPO{}).Where("payment_status = ?", biz.PaymentPaid).Select("COALESCE(SUM(total_cents),0)").Scan(&dashboard.TotalRevenueCents).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&OrderPO{}).Count(&dashboard.TotalOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&UserPO{}).Count(&dashboard.TotalUsers).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&ProductPO{}).Count(&dashboard.TotalProducts).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&OrderPO{}).Where("status = ?", biz.OrderPending).Count(&dashboard.PendingOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&ProductPO{}).Where("status = ? AND stock < 10", biz.ProductActive).Count(&dashboard.LowStockProducts).Error; err != nil {
		return nil, err
	}
	type trendRow struct {
		Date         string
		RevenueCents int64
		Orders       int64
	}
	var trendRows []trendRow
	start := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -6)
	if err := db.Model(&OrderPO{}).Select("DATE(orders.created_at) AS date, COALESCE(SUM(total_cents),0) AS revenue_cents, COUNT(*) AS orders").
		Where("payment_status = ? AND orders.created_at >= ?", biz.PaymentPaid, start).Group("DATE(orders.created_at)").Order("date ASC").Scan(&trendRows).Error; err != nil {
		return nil, err
	}
	trendMap := make(map[string]trendRow, len(trendRows))
	for _, row := range trendRows {
		trendMap[row.Date] = row
	}
	for i := 0; i < 7; i++ {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		row := trendMap[date]
		dashboard.SalesTrend = append(dashboard.SalesTrend, biz.SalesTrendEntry{Date: date, RevenueCents: row.RevenueCents, Orders: row.Orders})
	}
	recent, err := r.ListAdmin(ctx, biz.OrderFilter{Pagination: biz.Pagination{Page: 1, PageSize: 5}})
	if err != nil {
		return nil, err
	}
	dashboard.RecentOrders = recent.Items
	if err := db.Model(&OrderItemPO{}).Select("order_items.product_id, order_items.product_name AS name, SUM(order_items.quantity) AS quantity, SUM(order_items.line_total_cents) AS revenue_cents").
		Joins("JOIN orders ON orders.id = order_items.order_id").Where("orders.payment_status = ?", biz.PaymentPaid).
		Group("order_items.product_id, order_items.product_name").Order("quantity DESC, revenue_cents DESC").Limit(5).Scan(&dashboard.TopProducts).Error; err != nil {
		return nil, err
	}
	if dashboard.TopProducts == nil {
		dashboard.TopProducts = []biz.TopProduct{}
	}
	return dashboard, nil
}
