package main

import (
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/go-kratos/beer-shop/internal/conf"
	"github.com/go-kratos/kratos/v3"
	kgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

var (
	Name       = "beer-shop"
	Version    = "1.0.0"
	configPath string
)

func init() { flag.StringVar(&configPath, "conf", "../../configs", "configuration file or directory") }

func newApp(logger *slog.Logger, grpcServer *kgrpc.Server, httpServer *khttp.Server) *kratos.App {
	return kratos.New(kratos.Name(Name), kratos.Version(Version), kratos.Logger(logger),
		kratos.Server(grpcServer, httpServer), kratos.StopTimeout(15*time.Second))
}

func main() {
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	bootstrap, err := conf.Load(configPath)
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}
	app, cleanup, err := wireApp(bootstrap.Server, bootstrap.Database, bootstrap.Redis, bootstrap.Auth, bootstrap.Seed, logger)
	if err != nil {
		logger.Error("initialize application", "error", err)
		os.Exit(1)
	}
	defer cleanup()
	logger.Info("starting application", "service", Name, "version", Version)
	if err := app.Run(); err != nil {
		logger.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}
