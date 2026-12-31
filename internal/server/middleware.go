package server

import (
	"context"
	"log/slog"
	"strings"
	"time"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/pkg/authjwt"
	jwtmiddleware "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/transport"
	jwt "github.com/golang-jwt/jwt/v5"
)

func requestLogger(logger *slog.Logger) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, request any) (any, error) {
			start := time.Now()
			reply, err := next(ctx, request)
			operation, kind := "", "server"
			if tr, ok := transport.FromServerContext(ctx); ok {
				operation, kind = tr.Operation(), tr.Kind().String()
			}
			attrs := []any{"kind", kind, "operation", operation, "latency_ms", time.Since(start).Milliseconds()}
			if err != nil {
				se := kerrors.FromError(err)
				attrs = append(attrs, "code", se.Code, "reason", se.Reason, "error", err)
				logger.Error("request failed", attrs...)
			} else {
				logger.Info("request completed", attrs...)
			}
			return reply, err
		}
	}
}

func requiresAuth(operation string) bool {
	switch operation {
	case v1.OperationAuthServiceRegister, v1.OperationAuthServiceLogin,
		v1.OperationCatalogServiceListProducts, v1.OperationCatalogServiceGetProduct, v1.OperationCatalogServiceGetStyles,
		"/grpc.health.v1.Health/Check", "/grpc.health.v1.Health/Watch":
		return false
	default:
		return true
	}
}

func activeAndRBAC(users biz.UserRepo) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, request any) (any, error) {
			userID, tokenRole, ok := authjwt.Identity(ctx)
			if !ok {
				return nil, biz.ErrUnauthorized
			}
			user, err := users.GetByID(ctx, userID)
			if err != nil {
				return nil, err
			}
			if !user.Active {
				return nil, biz.ErrInactiveUser
			}
			operation := ""
			if tr, ok := transport.FromServerContext(ctx); ok {
				operation = tr.Operation()
			}
			if strings.HasPrefix(operation, "/beershop.v1.AdminService/") && (tokenRole != biz.RoleAdmin || user.Role != biz.RoleAdmin) {
				return nil, biz.ErrForbidden
			}
			return next(ctx, request)
		}
	}
}

func authMiddleware(tokens *authjwt.Manager, users biz.UserRepo) middleware.Middleware {
	jwtAuth := jwtmiddleware.Server(tokens.KeyFunc, jwtmiddleware.WithSigningMethod(jwt.SigningMethodHS256),
		jwtmiddleware.WithClaims(func() jwt.Claims { return tokens.ClaimsFactory() }),
		jwtmiddleware.WithParserOptions(tokens.ParserOptions()...))
	return selector.Server(jwtAuth, activeAndRBAC(users)).Match(func(_ context.Context, operation string) bool { return requiresAuth(operation) }).Build()
}
