package server

import (
	"context"
	"errors"
	"testing"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/pkg/authjwt"
	jwtmiddleware "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	"github.com/go-kratos/kratos/v3/transport"
	jwt "github.com/golang-jwt/jwt/v5"
)

type middlewareUsers struct{ user *biz.User }

func (r *middlewareUsers) Create(context.Context, *biz.User) error { return nil }
func (r *middlewareUsers) GetByEmail(context.Context, string) (*biz.User, error) {
	return nil, biz.ErrUserNotFound
}
func (r *middlewareUsers) GetByID(context.Context, int64) (*biz.User, error) {
	if r.user == nil {
		return nil, biz.ErrUserNotFound
	}
	copy := *r.user
	return &copy, nil
}
func (r *middlewareUsers) List(context.Context, biz.Pagination, string) (*biz.UserList, error) {
	return nil, nil
}
func (r *middlewareUsers) SetActive(context.Context, int64, bool) (*biz.User, error) { return nil, nil }

type testTransport struct{ operation string }

func (t testTransport) Kind() transport.Kind            { return transport.KindHTTP }
func (t testTransport) Endpoint() string                { return "http://test" }
func (t testTransport) Operation() string               { return t.operation }
func (t testTransport) RequestHeader() transport.Header { return nil }
func (t testTransport) ReplyHeader() transport.Header   { return nil }

func identityContext(userID string, role, operation string) context.Context {
	claims := &authjwt.Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: userID}}
	ctx := jwtmiddleware.NewContext(context.Background(), claims)
	return transport.NewServerContext(ctx, testTransport{operation: operation})
}

func TestActiveUserIsCheckedOnEveryProtectedRequest(t *testing.T) {
	repo := &middlewareUsers{user: &biz.User{ID: 1, Role: biz.RoleCustomer, Active: false}}
	called := false
	handler := activeAndRBAC(repo)(func(context.Context, any) (any, error) { called = true; return "ok", nil })
	if _, err := handler(identityContext("1", biz.RoleCustomer, v1.OperationOrderServiceCheckout), nil); !errors.Is(err, biz.ErrInactiveUser) {
		t.Fatalf("inactive request error = %v", err)
	}
	if called {
		t.Fatal("inactive user reached business handler")
	}
	repo.user.Active = true
	reply, err := handler(identityContext("1", biz.RoleCustomer, v1.OperationOrderServiceCheckout), nil)
	if err != nil || reply != "ok" || !called {
		t.Fatalf("active request = %v, %v, called=%v", reply, err, called)
	}
}

func TestAdminRBACUsesTokenAndCurrentDatabaseRole(t *testing.T) {
	repo := &middlewareUsers{user: &biz.User{ID: 1, Role: biz.RoleCustomer, Active: true}}
	handler := activeAndRBAC(repo)(func(context.Context, any) (any, error) { return "ok", nil })
	if _, err := handler(identityContext("1", biz.RoleAdmin, v1.OperationAdminServiceListUsers), nil); !errors.Is(err, biz.ErrForbidden) {
		t.Fatalf("stale admin token error = %v", err)
	}
	repo.user.Role = biz.RoleAdmin
	if _, err := handler(identityContext("1", biz.RoleCustomer, v1.OperationAdminServiceListUsers), nil); !errors.Is(err, biz.ErrForbidden) {
		t.Fatalf("customer token error = %v", err)
	}
	if reply, err := handler(identityContext("1", biz.RoleAdmin, v1.OperationAdminServiceListUsers), nil); err != nil || reply != "ok" {
		t.Fatalf("admin request = %v, %v", reply, err)
	}
}

func TestPublicOperationsDoNotRequireJWT(t *testing.T) {
	public := []string{v1.OperationAuthServiceRegister, v1.OperationAuthServiceLogin, v1.OperationCatalogServiceListProducts, v1.OperationCatalogServiceGetProduct, v1.OperationCatalogServiceGetStyles}
	for _, operation := range public {
		if requiresAuth(operation) {
			t.Errorf("%s should be public", operation)
		}
	}
	for _, operation := range []string{v1.OperationAuthServiceMe, v1.OperationCartServiceAddItem, v1.OperationOrderServiceCheckout, v1.OperationAdminServiceGetDashboard} {
		if !requiresAuth(operation) {
			t.Errorf("%s should require auth", operation)
		}
	}
}
