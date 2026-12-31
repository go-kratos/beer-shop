package service

import (
	"context"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/pkg/authjwt"
)

func identity(ctx context.Context) (int64, string, error) {
	id, role, ok := authjwt.Identity(ctx)
	if !ok {
		return 0, "", biz.ErrUnauthorized
	}
	return id, role, nil
}

type AuthService struct {
	v1.UnimplementedAuthServiceServer
	auth   *biz.AuthUsecase
	tokens *authjwt.Manager
}

func NewAuthService(auth *biz.AuthUsecase, tokens *authjwt.Manager) *AuthService {
	return &AuthService{auth: auth, tokens: tokens}
}
func (s *AuthService) authReply(user *biz.User) (*v1.AuthReply, error) {
	token, expires, err := s.tokens.Issue(user)
	if err != nil {
		return nil, err
	}
	return &v1.AuthReply{AccessToken: token, TokenType: "Bearer", ExpiresIn: expires, User: toUser(user)}, nil
}
func (s *AuthService) Register(ctx context.Context, request *v1.RegisterRequest) (*v1.AuthReply, error) {
	user, err := s.auth.Register(ctx, request.Email, request.Password, request.Name)
	if err != nil {
		return nil, err
	}
	return s.authReply(user)
}
func (s *AuthService) Login(ctx context.Context, request *v1.LoginRequest) (*v1.AuthReply, error) {
	user, err := s.auth.Login(ctx, request.Email, request.Password)
	if err != nil {
		return nil, err
	}
	return s.authReply(user)
}
func (s *AuthService) Me(ctx context.Context, _ *v1.Empty) (*v1.UserReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	user, err := s.auth.Me(ctx, id)
	if err != nil {
		return nil, err
	}
	return &v1.UserReply{User: toUser(user)}, nil
}
func (s *AuthService) Logout(ctx context.Context, _ *v1.Empty) (*v1.Empty, error) {
	if _, _, err := identity(ctx); err != nil {
		return nil, err
	}
	return &v1.Empty{}, nil
}

type CatalogService struct {
	v1.UnimplementedCatalogServiceServer
	catalog *biz.CatalogUsecase
}

func NewCatalogService(catalog *biz.CatalogUsecase) *CatalogService {
	return &CatalogService{catalog: catalog}
}
func (s *CatalogService) ListProducts(ctx context.Context, request *v1.ListProductsRequest) (*v1.ListProductsReply, error) {
	list, err := s.catalog.List(ctx, biz.ProductFilter{Pagination: biz.Pagination{Page: request.Page, PageSize: request.PageSize},
		Search: request.Search, Style: request.Style, Sort: request.Sort, Featured: request.Featured})
	if err != nil {
		return nil, err
	}
	items := make([]*v1.Product, 0, len(list.Items))
	for i := range list.Items {
		items = append(items, toProduct(&list.Items[i]))
	}
	return &v1.ListProductsReply{Items: items, Total: list.Total, Page: list.Pagination.Page, PageSize: list.Pagination.PageSize}, nil
}
func (s *CatalogService) GetProduct(ctx context.Context, request *v1.ProductRequest) (*v1.ProductReply, error) {
	product, err := s.catalog.Get(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.ProductReply{Product: toProduct(product)}, nil
}
func (s *CatalogService) GetStyles(ctx context.Context, _ *v1.Empty) (*v1.StylesReply, error) {
	styles, err := s.catalog.Styles(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.StylesReply{Styles: append([]string{}, styles...)}, nil
}
