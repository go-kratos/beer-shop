package biz

import (
	"context"
	"strings"
)

type AdminUsecase struct {
	products  ProductRepo
	users     UserRepo
	dashboard DashboardRepo
}

func NewAdminUsecase(products ProductRepo, users UserRepo, dashboard DashboardRepo) *AdminUsecase {
	return &AdminUsecase{products: products, users: users, dashboard: dashboard}
}

func (uc *AdminUsecase) ListProducts(ctx context.Context, page, pageSize int32, search string) (*ProductList, error) {
	return uc.products.List(ctx, ProductFilter{Pagination: NormalizePage(page, pageSize), Search: strings.TrimSpace(search), IncludeInactive: true, Sort: "newest"})
}
func (uc *AdminUsecase) GetProduct(ctx context.Context, id int64) (*Product, error) {
	if id <= 0 {
		return nil, ErrProductNotFound
	}
	return uc.products.GetAdmin(ctx, id)
}
func (uc *AdminUsecase) CreateProduct(ctx context.Context, input ProductInput) (*Product, error) {
	if err := validateProduct(&input); err != nil {
		return nil, err
	}
	product := productFromInput(input)
	if err := uc.products.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}
func (uc *AdminUsecase) UpdateProduct(ctx context.Context, id int64, input ProductInput) (*Product, error) {
	if id <= 0 {
		return nil, ErrProductNotFound
	}
	if err := validateProduct(&input); err != nil {
		return nil, err
	}
	product := productFromInput(input)
	product.ID = id
	if err := uc.products.Update(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}
func (uc *AdminUsecase) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrProductNotFound
	}
	return uc.products.Archive(ctx, id)
}
func (uc *AdminUsecase) ListUsers(ctx context.Context, page, pageSize int32, search string) (*UserList, error) {
	return uc.users.List(ctx, NormalizePage(page, pageSize), strings.TrimSpace(search))
}
func (uc *AdminUsecase) SetUserActive(ctx context.Context, actorID, userID int64, active bool) (*User, error) {
	if actorID == userID && !active {
		return nil, ErrSelfDisable
	}
	if userID <= 0 {
		return nil, ErrUserNotFound
	}
	return uc.users.SetActive(ctx, userID, active)
}
func (uc *AdminUsecase) Dashboard(ctx context.Context) (*Dashboard, error) {
	return uc.dashboard.Dashboard(ctx)
}
