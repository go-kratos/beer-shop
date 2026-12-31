package service

import "github.com/google/wire"

var ProviderSet = wire.NewSet(NewAuthService, NewCatalogService, NewCartService, NewAddressService, NewOrderService, NewAdminService)
