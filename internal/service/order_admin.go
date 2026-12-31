package service

import (
	"context"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
)

type OrderService struct {
	v1.UnimplementedOrderServiceServer
	orders *biz.OrderUsecase
}

func NewOrderService(orders *biz.OrderUsecase) *OrderService { return &OrderService{orders: orders} }
func (s *OrderService) Checkout(ctx context.Context, request *v1.CheckoutRequest) (*v1.OrderReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	order, err := s.orders.Checkout(ctx, id, biz.CheckoutInput{AddressID: request.AddressId, PaymentMethod: request.PaymentMethod,
		CouponCode: request.GetCouponCode(), Remark: request.GetRemark()})
	if err != nil {
		return nil, err
	}
	return &v1.OrderReply{Order: toOrder(order)}, nil
}
func orderListReply(list *biz.OrderList) *v1.ListOrdersReply {
	items := make([]*v1.Order, 0, len(list.Items))
	for i := range list.Items {
		items = append(items, toOrder(&list.Items[i]))
	}
	return &v1.ListOrdersReply{Items: items, Total: list.Total, Page: list.Pagination.Page, PageSize: list.Pagination.PageSize}
}
func (s *OrderService) ListOrders(ctx context.Context, request *v1.ListOrdersRequest) (*v1.ListOrdersReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.orders.List(ctx, id, request.Page, request.PageSize)
	if err != nil {
		return nil, err
	}
	return orderListReply(list), nil
}
func (s *OrderService) GetOrder(ctx context.Context, request *v1.OrderRequest) (*v1.OrderReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	order, err := s.orders.Get(ctx, id, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.OrderReply{Order: toOrder(order)}, nil
}
func (s *OrderService) PayOrder(ctx context.Context, request *v1.OrderRequest) (*v1.OrderReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	order, err := s.orders.Pay(ctx, id, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.OrderReply{Order: toOrder(order)}, nil
}
func (s *OrderService) CancelOrder(ctx context.Context, request *v1.OrderRequest) (*v1.OrderReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	order, err := s.orders.Cancel(ctx, id, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.OrderReply{Order: toOrder(order)}, nil
}

type AdminService struct {
	v1.UnimplementedAdminServiceServer
	admin  *biz.AdminUsecase
	orders *biz.OrderUsecase
}

func NewAdminService(admin *biz.AdminUsecase, orders *biz.OrderUsecase) *AdminService {
	return &AdminService{admin: admin, orders: orders}
}
func (s *AdminService) GetDashboard(ctx context.Context, _ *v1.Empty) (*v1.Dashboard, error) {
	dashboard, err := s.admin.Dashboard(ctx)
	if err != nil {
		return nil, err
	}
	return toDashboard(dashboard), nil
}
func productListReply(list *biz.ProductList) *v1.ListProductsReply {
	items := make([]*v1.Product, 0, len(list.Items))
	for i := range list.Items {
		items = append(items, toProduct(&list.Items[i]))
	}
	return &v1.ListProductsReply{Items: items, Total: list.Total, Page: list.Pagination.Page, PageSize: list.Pagination.PageSize}
}
func (s *AdminService) ListProducts(ctx context.Context, request *v1.AdminListProductsRequest) (*v1.ListProductsReply, error) {
	list, err := s.admin.ListProducts(ctx, request.Page, request.PageSize, request.Search)
	if err != nil {
		return nil, err
	}
	return productListReply(list), nil
}
func (s *AdminService) GetProduct(ctx context.Context, request *v1.ProductRequest) (*v1.ProductReply, error) {
	product, err := s.admin.GetProduct(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.ProductReply{Product: toProduct(product)}, nil
}
func (s *AdminService) CreateProduct(ctx context.Context, request *v1.CreateProductRequest) (*v1.ProductReply, error) {
	product, err := s.admin.CreateProduct(ctx, productInputFromCreate(request))
	if err != nil {
		return nil, err
	}
	return &v1.ProductReply{Product: toProduct(product)}, nil
}
func (s *AdminService) UpdateProduct(ctx context.Context, request *v1.UpdateProductRequest) (*v1.ProductReply, error) {
	product, err := s.admin.UpdateProduct(ctx, request.Id, productInputFromUpdate(request))
	if err != nil {
		return nil, err
	}
	return &v1.ProductReply{Product: toProduct(product)}, nil
}
func (s *AdminService) DeleteProduct(ctx context.Context, request *v1.ProductRequest) (*v1.Empty, error) {
	if err := s.admin.DeleteProduct(ctx, request.Id); err != nil {
		return nil, err
	}
	return &v1.Empty{}, nil
}
func (s *AdminService) ListOrders(ctx context.Context, request *v1.AdminListOrdersRequest) (*v1.ListOrdersReply, error) {
	list, err := s.orders.AdminList(ctx, biz.OrderFilter{Pagination: biz.Pagination{Page: request.Page, PageSize: request.PageSize}, Status: request.Status, Search: request.Search})
	if err != nil {
		return nil, err
	}
	return orderListReply(list), nil
}
func (s *AdminService) GetOrder(ctx context.Context, request *v1.OrderRequest) (*v1.OrderReply, error) {
	order, err := s.orders.AdminGet(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.OrderReply{Order: toOrder(order)}, nil
}
func (s *AdminService) UpdateOrderStatus(ctx context.Context, request *v1.UpdateOrderStatusRequest) (*v1.OrderReply, error) {
	order, err := s.orders.AdminUpdateStatus(ctx, request.Id, request.Status)
	if err != nil {
		return nil, err
	}
	return &v1.OrderReply{Order: toOrder(order)}, nil
}
func (s *AdminService) ListUsers(ctx context.Context, request *v1.ListUsersRequest) (*v1.ListUsersReply, error) {
	list, err := s.admin.ListUsers(ctx, request.Page, request.PageSize, request.Search)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.User, 0, len(list.Items))
	for i := range list.Items {
		items = append(items, toUser(&list.Items[i]))
	}
	return &v1.ListUsersReply{Items: items, Total: list.Total, Page: list.Pagination.Page, PageSize: list.Pagination.PageSize}, nil
}
func (s *AdminService) UpdateUserActive(ctx context.Context, request *v1.UpdateUserActiveRequest) (*v1.UserReply, error) {
	actor, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	user, err := s.admin.SetUserActive(ctx, actor, request.Id, request.Active)
	if err != nil {
		return nil, err
	}
	return &v1.UserReply{User: toUser(user)}, nil
}
