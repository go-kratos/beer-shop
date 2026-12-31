package biz

import "context"

type CartUsecase struct{ carts CartRepo }

func NewCartUsecase(carts CartRepo) *CartUsecase { return &CartUsecase{carts: carts} }

func (uc *CartUsecase) Get(ctx context.Context, userID int64) (*Cart, error) {
	cart, err := uc.carts.Get(ctx, userID)
	if cart != nil && cart.Items == nil {
		cart.Items = []CartItem{}
	}
	return cart, err
}

func (uc *CartUsecase) Add(ctx context.Context, userID, productID int64, quantity int32) (*Cart, error) {
	if productID <= 0 || quantity < 1 || quantity > 99 {
		return nil, InvalidInput("productId must be positive and quantity must be 1-99")
	}
	if err := uc.carts.Add(ctx, userID, productID, quantity); err != nil {
		return nil, err
	}
	return uc.Get(ctx, userID)
}

func (uc *CartUsecase) Set(ctx context.Context, userID, productID int64, quantity int32) (*Cart, error) {
	if productID <= 0 || quantity < 0 || quantity > 99 {
		return nil, InvalidInput("productId must be positive and quantity must be 0-99")
	}
	if err := uc.carts.Set(ctx, userID, productID, quantity); err != nil {
		return nil, err
	}
	return uc.Get(ctx, userID)
}

func (uc *CartUsecase) Delete(ctx context.Context, userID, productID int64) (*Cart, error) {
	if productID <= 0 {
		return nil, InvalidInput("productId must be positive")
	}
	if err := uc.carts.Delete(ctx, userID, productID); err != nil {
		return nil, err
	}
	return uc.Get(ctx, userID)
}

func (uc *CartUsecase) Clear(ctx context.Context, userID int64) (*Cart, error) {
	if err := uc.carts.Clear(ctx, userID); err != nil {
		return nil, err
	}
	return uc.Get(ctx, userID)
}
