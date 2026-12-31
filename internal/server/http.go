package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	"github.com/go-kratos/beer-shop/internal/data"
	"github.com/go-kratos/beer-shop/internal/service"
	"github.com/go-kratos/beer-shop/pkg/apijson"
	"github.com/go-kratos/beer-shop/pkg/authjwt"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

func corsFilter(origins []string) khttp.FilterFunc {
	allowed := make(map[string]struct{}, len(origins))
	wildcard := false
	for _, origin := range origins {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin == "*" {
			wildcard = true
		} else if origin != "" {
			allowed[origin] = struct{}{}
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
			origin := strings.TrimRight(request.Header.Get("Origin"), "/")
			_, ok := allowed[origin]
			if origin != "" && (ok || wildcard) {
				if wildcard {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				} else {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
			if request.Method == http.MethodOptions {
				if origin != "" && !ok && !wildcard {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, request)
		})
	}
}

func NewHTTPServer(config *conf.Server, tokens *authjwt.Manager, users biz.UserRepo, database *data.Data, logger *slog.Logger,
	auth *service.AuthService, catalog *service.CatalogService, cart *service.CartService, addresses *service.AddressService,
	orders *service.OrderService, admin *service.AdminService) *khttp.Server {
	options := []khttp.ServerOption{
		khttp.Middleware(recovery.Recovery(), requestLogger(logger), authMiddleware(tokens, users)),
		khttp.RequestDecoder(apijson.RequestDecoder), khttp.ResponseEncoder(apijson.ResponseEncoder),
		khttp.ErrorEncoder(apijson.ErrorEncoder),
		khttp.Filter(corsFilter(config.GetCorsOrigins())),
	}
	if config.GetHttp().GetNetwork() != "" {
		options = append(options, khttp.Network(config.GetHttp().GetNetwork()))
	}
	if config.GetHttp().GetAddress() != "" {
		options = append(options, khttp.Address(config.GetHttp().GetAddress()))
	}
	if config.GetHttp().GetTimeout() != nil {
		options = append(options, khttp.Timeout(config.GetHttp().GetTimeout().AsDuration()))
	}
	server := khttp.NewServer(options...)
	v1.RegisterAuthServiceHTTPServer(server, auth)
	v1.RegisterCatalogServiceHTTPServer(server, catalog)
	v1.RegisterCartServiceHTTPServer(server, cart)
	v1.RegisterAddressServiceHTTPServer(server, addresses)
	v1.RegisterOrderServiceHTTPServer(server, orders)
	v1.RegisterAdminServiceHTTPServer(server, admin)
	server.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { writeHealth(w, http.StatusOK, "ok") })
	server.HandleFunc("/readyz", func(w http.ResponseWriter, request *http.Request) {
		if err := database.Ready(request.Context()); err != nil {
			logger.Error("readiness check failed", "error", err)
			writeHealth(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writeHealth(w, http.StatusOK, "ready")
	})
	return server
}

func writeHealth(w http.ResponseWriter, status int, value string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": value})
}
