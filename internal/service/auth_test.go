package service

import (
	"context"
	"errors"
	"testing"
	"time"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	"github.com/go-kratos/beer-shop/pkg/authjwt"
	"google.golang.org/protobuf/types/known/durationpb"
)

type serviceUsers struct{ user *biz.User }

func (r *serviceUsers) Create(_ context.Context, user *biz.User) error {
	user.ID = 1
	r.user = user
	return nil
}
func (r *serviceUsers) GetByEmail(_ context.Context, email string) (*biz.User, error) {
	if r.user == nil || r.user.Email != email {
		return nil, biz.ErrUserNotFound
	}
	copy := *r.user
	return &copy, nil
}
func (r *serviceUsers) GetByID(_ context.Context, id int64) (*biz.User, error) {
	if r.user == nil || r.user.ID != id {
		return nil, biz.ErrUserNotFound
	}
	copy := *r.user
	return &copy, nil
}
func (r *serviceUsers) List(context.Context, biz.Pagination, string) (*biz.UserList, error) {
	return &biz.UserList{Items: []biz.User{}}, nil
}
func (r *serviceUsers) SetActive(_ context.Context, _ int64, active bool) (*biz.User, error) {
	r.user.Active = active
	return r.user, nil
}

func TestAuthServiceRegisterLoginAndDTO(t *testing.T) {
	repo := &serviceUsers{}
	users := biz.NewAuthUsecase(repo, nil)
	tokens, err := authjwt.NewManager(&conf.Auth{Jwt: &conf.Auth_JWT{Secret: "service-test-secret-16", Issuer: "service-test", Audience: "web", ExpiresIn: durationpb.New(time.Hour)}})
	if err != nil {
		t.Fatal(err)
	}
	service := NewAuthService(users, tokens)
	registered, err := service.Register(context.Background(), &v1.RegisterRequest{Email: "Demo@Beer.Shop", Password: "Demo123!", Name: "Demo"})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if registered.AccessToken == "" || registered.TokenType != "Bearer" || registered.ExpiresIn != 3600 || registered.User.Email != "demo@beer.shop" || registered.User.Role != biz.RoleCustomer {
		t.Fatalf("AuthReply = %+v", registered)
	}
	loggedIn, err := service.Login(context.Background(), &v1.LoginRequest{Email: "demo@beer.shop", Password: "Demo123!"})
	if err != nil || loggedIn.User.Id != registered.User.Id {
		t.Fatalf("Login() = %+v, %v", loggedIn, err)
	}
	if _, err := service.Login(context.Background(), &v1.LoginRequest{Email: "demo@beer.shop", Password: "incorrect"}); !errors.Is(err, biz.ErrInvalidCredentials) {
		t.Fatalf("bad login error = %v", err)
	}
	if _, err := NewCartService(nil).GetCart(context.Background(), &v1.Empty{}); !errors.Is(err, biz.ErrUnauthorized) {
		t.Fatalf("missing identity error = %v", err)
	}
}
