package data

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/go-kratos/beer-shop/internal/biz"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func newTestData(t *testing.T) *Data {
	t.Helper()
	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", name)), &gorm.Config{TranslateError: true, Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	data := &Data{db: db}
	if err := data.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return data
}

func testUser(t *testing.T, data *Data, email string) *UserPO {
	t.Helper()
	user := &UserPO{Email: email, Name: email, Role: biz.RoleCustomer, Active: true, PasswordHash: "not-used"}
	if err := data.db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	return user
}

func testProduct(t *testing.T, data *Data, sku string, price int64, stock int32) *ProductPO {
	t.Helper()
	product := &ProductPO{SKU: sku, Name: sku, Slug: strings.ToLower(sku), Description: "完整商品描述", Story: "完整品牌故事",
		Style: "IPA", VolumeML: 500, PriceCents: price, Stock: stock, Status: biz.ProductActive, GalleryJSON: "[]", ImageURL: "https://example.com/beer.jpg"}
	if err := data.db.Create(product).Error; err != nil {
		t.Fatal(err)
	}
	return product
}

func testAddress(t *testing.T, data *Data, userID int64) *biz.Address {
	t.Helper()
	address := &biz.Address{Recipient: "测试收件人", Phone: "13800000000", Province: "上海市", City: "上海市", Detail: "精酿路 88 号"}
	if err := NewAddressRepo(data).Create(context.Background(), userID, address); err != nil {
		t.Fatal(err)
	}
	return address
}

func productStock(t *testing.T, data *Data, id int64) int32 {
	t.Helper()
	var product ProductPO
	if err := data.db.First(&product, id).Error; err != nil {
		t.Fatal(err)
	}
	return product.Stock
}

func requireReason(t *testing.T, err error, reason string) {
	t.Helper()
	if err == nil || kerrors.FromError(err).Reason != reason {
		t.Fatalf("error = %v, want reason %s", err, reason)
	}
}

func TestCheckoutCommitAndFailureRollback(t *testing.T) {
	ctx := context.Background()
	data := newTestData(t)
	owner := testUser(t, data, "owner@beer.shop")
	stranger := testUser(t, data, "stranger@beer.shop")
	first := testProduct(t, data, "FIRST", 1000, 5)
	second := testProduct(t, data, "SECOND", 500, 0)
	address := testAddress(t, data, owner.ID)
	foreignAddress := testAddress(t, data, stranger.ID)
	if err := data.db.Create([]CartItemPO{{UserID: owner.ID, ProductID: first.ID, Quantity: 2}, {UserID: owner.ID, ProductID: second.ID, Quantity: 1}}).Error; err != nil {
		t.Fatal(err)
	}
	orders := NewOrderRepo(data)
	if _, err := orders.Checkout(ctx, owner.ID, biz.CheckoutInput{AddressID: foreignAddress.ID, PaymentMethod: biz.PaymentMock}); !errors.Is(err, biz.ErrAddressNotFound) {
		t.Fatalf("foreign address error = %v", err)
	}
	if _, err := orders.Checkout(ctx, owner.ID, biz.CheckoutInput{AddressID: address.ID, PaymentMethod: biz.PaymentMock}); err == nil {
		t.Fatal("out-of-stock checkout must fail")
	} else {
		requireReason(t, err, "INSUFFICIENT_STOCK")
	}
	var orderCount, cartCount int64
	if err := data.db.Model(&OrderPO{}).Count(&orderCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := data.db.Model(&CartItemPO{}).Count(&cartCount).Error; err != nil {
		t.Fatal(err)
	}
	if orderCount != 0 || cartCount != 2 || productStock(t, data, first.ID) != 5 {
		t.Fatalf("failed checkout did not roll back: orders=%d cart=%d stock=%d", orderCount, cartCount, productStock(t, data, first.ID))
	}
	if err := data.db.Model(&ProductPO{}).Where("id = ?", second.ID).Update("stock", 10).Error; err != nil {
		t.Fatal(err)
	}
	order, err := orders.Checkout(ctx, owner.ID, biz.CheckoutInput{AddressID: address.ID, PaymentMethod: biz.PaymentMock})
	if err != nil {
		t.Fatalf("Checkout() error = %v", err)
	}
	if order.Status != biz.OrderPending || order.PaymentStatus != biz.PaymentUnpaid || order.SubtotalCents != 2500 || order.ShippingCents != 1200 || order.TotalCents != 3700 || len(order.Items) != 2 {
		t.Fatalf("unexpected order: %+v", order)
	}
	if order.Items[0].SKU != "FIRST" || order.Items[0].LineTotalCents != 2000 || order.ShippingAddress.ID != address.ID {
		t.Fatalf("snapshot missing: %+v", order)
	}
	if productStock(t, data, first.ID) != 3 || productStock(t, data, second.ID) != 9 {
		t.Fatal("successful checkout did not deduct stock")
	}
	if err := data.db.Model(&CartItemPO{}).Count(&cartCount).Error; err != nil {
		t.Fatal(err)
	}
	if cartCount != 0 {
		t.Fatalf("cart not cleared: %d", cartCount)
	}
	if _, err := orders.GetForUser(ctx, stranger.ID, order.ID); !errors.Is(err, biz.ErrOrderNotFound) {
		t.Fatalf("cross-user get error = %v", err)
	}
	if _, err := orders.PayForUser(ctx, stranger.ID, order.ID); !errors.Is(err, biz.ErrOrderNotFound) {
		t.Fatalf("cross-user pay error = %v", err)
	}
	paid, err := orders.PayForUser(ctx, owner.ID, order.ID)
	if err != nil || paid.Status != biz.OrderPaid || paid.PaymentStatus != biz.PaymentPaid || paid.PaidAt == nil {
		t.Fatalf("PayForUser() = %+v, %v", paid, err)
	}
	if _, err := orders.CancelForUser(ctx, owner.ID, order.ID); !errors.Is(err, biz.ErrInvalidTransition) {
		t.Fatalf("cancel paid order error = %v", err)
	}
	if productStock(t, data, first.ID) != 3 {
		t.Fatal("invalid cancellation changed stock")
	}
}

func TestCancelRestoresStockExactlyOnce(t *testing.T) {
	ctx := context.Background()
	data := newTestData(t)
	owner := testUser(t, data, "owner@beer.shop")
	stranger := testUser(t, data, "stranger@beer.shop")
	product := testProduct(t, data, "CANCEL", 10000, 10)
	address := testAddress(t, data, owner.ID)
	if err := data.db.Create(&CartItemPO{UserID: owner.ID, ProductID: product.ID, Quantity: 2}).Error; err != nil {
		t.Fatal(err)
	}
	orders := NewOrderRepo(data)
	order, err := orders.Checkout(ctx, owner.ID, biz.CheckoutInput{AddressID: address.ID, PaymentMethod: biz.PaymentMock, CouponCode: "WELCOME10"})
	if err != nil {
		t.Fatal(err)
	}
	if order.SubtotalCents != 20000 || order.DiscountCents != 2000 || order.ShippingCents != 0 || order.TotalCents != 18000 {
		t.Fatalf("incorrect totals: %+v", order)
	}
	if productStock(t, data, product.ID) != 8 {
		t.Fatal("stock not deducted")
	}
	if _, err := orders.CancelForUser(ctx, stranger.ID, order.ID); !errors.Is(err, biz.ErrOrderNotFound) {
		t.Fatalf("cross-user cancel error = %v", err)
	}
	cancelled, err := orders.CancelForUser(ctx, owner.ID, order.ID)
	if err != nil || cancelled.Status != biz.OrderCancelled {
		t.Fatalf("CancelForUser() = %+v, %v", cancelled, err)
	}
	if productStock(t, data, product.ID) != 10 {
		t.Fatalf("stock = %d, want 10", productStock(t, data, product.ID))
	}
	if _, err := orders.CancelForUser(ctx, owner.ID, order.ID); !errors.Is(err, biz.ErrInvalidTransition) {
		t.Fatalf("second cancel error = %v", err)
	}
	if productStock(t, data, product.ID) != 10 {
		t.Fatal("second cancellation restored stock twice")
	}
	if _, err := orders.UpdateStatus(ctx, order.ID, biz.OrderPaid); !errors.Is(err, biz.ErrInvalidTransition) {
		t.Fatalf("cancelled -> paid error = %v", err)
	}
}

func TestCashOnDeliveryAndAdminTransitions(t *testing.T) {
	ctx := context.Background()
	data := newTestData(t)
	user := testUser(t, data, "cod@beer.shop")
	product := testProduct(t, data, "COD", 2000, 4)
	address := testAddress(t, data, user.ID)
	if err := data.db.Create(&CartItemPO{UserID: user.ID, ProductID: product.ID, Quantity: 1}).Error; err != nil {
		t.Fatal(err)
	}
	orders := NewOrderRepo(data)
	order, err := orders.Checkout(ctx, user.ID, biz.CheckoutInput{AddressID: address.ID, PaymentMethod: biz.PaymentCOD})
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != biz.OrderProcessing || order.PaymentStatus != biz.PaymentUnpaid {
		t.Fatalf("COD initial state = %+v", order)
	}
	if _, err := orders.PayForUser(ctx, user.ID, order.ID); !errors.Is(err, biz.ErrInvalidTransition) {
		t.Fatalf("COD mock pay error = %v", err)
	}
	if _, err := orders.UpdateStatus(ctx, order.ID, biz.OrderCompleted); !errors.Is(err, biz.ErrInvalidTransition) {
		t.Fatal("skipping states must fail")
	}
	shipped, err := orders.UpdateStatus(ctx, order.ID, biz.OrderShipped)
	if err != nil || shipped.Status != biz.OrderShipped {
		t.Fatalf("ship = %+v, %v", shipped, err)
	}
	completed, err := orders.UpdateStatus(ctx, order.ID, biz.OrderCompleted)
	if err != nil || completed.Status != biz.OrderCompleted {
		t.Fatalf("complete = %+v, %v", completed, err)
	}
	if _, err := orders.UpdateStatus(ctx, order.ID, biz.OrderShipped); !errors.Is(err, biz.ErrInvalidTransition) {
		t.Fatal("backward transition must fail")
	}
}

func TestCartAddValidatesAggregateQuantityAndStock(t *testing.T) {
	ctx := context.Background()
	data := newTestData(t)
	user := testUser(t, data, "cart@beer.shop")
	product := testProduct(t, data, "CART", 1000, 100)
	carts := NewCartRepo(data)
	if err := carts.Add(ctx, user.ID, product.ID, 98); err != nil {
		t.Fatal(err)
	}
	if err := carts.Add(ctx, user.ID, product.ID, 2); err == nil {
		t.Fatal("aggregate quantity above 99 must fail")
	}
	cart, err := carts.Get(ctx, user.ID)
	if err != nil || len(cart.Items) != 1 || cart.Items[0].Quantity != 98 {
		t.Fatalf("failed add changed cart: %+v, %v", cart, err)
	}
	if err := data.db.Model(&ProductPO{}).Where("id = ?", product.ID).Update("stock", 6).Error; err != nil {
		t.Fatal(err)
	}
	if err := carts.Set(ctx, user.ID, product.ID, 6); err != nil {
		t.Fatal(err)
	}
	if err := carts.Add(ctx, user.ID, product.ID, 1); err == nil {
		t.Fatal("aggregate quantity above stock must fail")
	}
	if err := carts.Set(ctx, user.ID, product.ID, 0); err != nil {
		t.Fatal(err)
	}
	cart, err = carts.Get(ctx, user.ID)
	if err != nil || len(cart.Items) != 0 || cart.Items == nil || cart.TotalCents != 0 || cart.ShippingCents != 0 {
		t.Fatalf("empty cart = %#v, %v", cart, err)
	}
}

func TestSeedProductsAreComplete(t *testing.T) {
	products := seedProducts()
	if len(products) < 8 {
		t.Fatalf("seed products = %d", len(products))
	}
	seen := map[string]bool{}
	for _, product := range products {
		if seen[product.SKU] || product.SKU == "" || product.Name == "" || product.Description == "" || product.Story == "" || product.Subtitle == "" {
			t.Fatalf("incomplete/duplicate seed: %+v", product)
		}
		if !strings.HasPrefix(product.ImageURL, "https://images.unsplash.com/") || len(product.GalleryURLs) == 0 || product.PriceCents <= 0 {
			t.Fatalf("invalid seed media/price: %+v", product)
		}
		seen[product.SKU] = true
	}
}

func TestConcurrentCancellationRestoresStockOnce(t *testing.T) {
	ctx := context.Background()
	data := newTestData(t)
	user := testUser(t, data, "race@beer.shop")
	product := testProduct(t, data, "RACE", 2000, 5)
	address := testAddress(t, data, user.ID)
	if err := data.db.Create(&CartItemPO{UserID: user.ID, ProductID: product.ID, Quantity: 2}).Error; err != nil {
		t.Fatal(err)
	}
	orders := NewOrderRepo(data)
	order, err := orders.Checkout(ctx, user.ID, biz.CheckoutInput{AddressID: address.ID, PaymentMethod: biz.PaymentMock})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	errorsCh := make(chan error, 2)
	var wait sync.WaitGroup
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			_, cancelErr := orders.CancelForUser(ctx, user.ID, order.ID)
			errorsCh <- cancelErr
		}()
	}
	close(start)
	wait.Wait()
	close(errorsCh)
	succeeded := 0
	for cancelErr := range errorsCh {
		if cancelErr == nil {
			succeeded++
		} else if !errors.Is(cancelErr, biz.ErrInvalidTransition) {
			t.Fatalf("unexpected concurrent cancel error: %v", cancelErr)
		}
	}
	if succeeded != 1 || productStock(t, data, product.ID) != 5 {
		t.Fatalf("successful cancellations=%d stock=%d", succeeded, productStock(t, data, product.ID))
	}
}
