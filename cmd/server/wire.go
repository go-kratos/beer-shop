//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	"github.com/go-kratos/beer-shop/internal/data"
	"github.com/go-kratos/beer-shop/internal/server"
	"github.com/go-kratos/beer-shop/internal/service"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

//go:generate go run -mod=mod github.com/google/wire/cmd/wire

func wireApp(serverConfig *conf.Server, databaseConfig *conf.Database, redisConfig *conf.Redis, authConfig *conf.Auth,
	seedConfig *conf.Seed, logger *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
