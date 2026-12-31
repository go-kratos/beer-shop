package server

import (
	"log/slog"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	"github.com/go-kratos/beer-shop/internal/service"
	"github.com/go-kratos/beer-shop/pkg/authjwt"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	kgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
)

func NewGRPCServer(config *conf.Server, tokens *authjwt.Manager, users biz.UserRepo, logger *slog.Logger,
	auth *service.AuthService, catalog *service.CatalogService, cart *service.CartService, addresses *service.AddressService,
	orders *service.OrderService, admin *service.AdminService) *kgrpc.Server {
	options := []kgrpc.ServerOption{kgrpc.Middleware(recovery.Recovery(), requestLogger(logger), authMiddleware(tokens, users))}
	if config.GetGrpc().GetNetwork() != "" {
		options = append(options, kgrpc.Network(config.GetGrpc().GetNetwork()))
	}
	if config.GetGrpc().GetAddress() != "" {
		options = append(options, kgrpc.Address(config.GetGrpc().GetAddress()))
	}
	if config.GetGrpc().GetTimeout() != nil {
		options = append(options, kgrpc.Timeout(config.GetGrpc().GetTimeout().AsDuration()))
	}
	server := kgrpc.NewServer(options...)
	v1.RegisterAuthServiceServer(server, auth)
	v1.RegisterCatalogServiceServer(server, catalog)
	v1.RegisterCartServiceServer(server, cart)
	v1.RegisterAddressServiceServer(server, addresses)
	v1.RegisterOrderServiceServer(server, orders)
	v1.RegisterAdminServiceServer(server, admin)
	return server
}
