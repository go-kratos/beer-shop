package biz

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewAuthUsecase,
	NewCatalogUsecase,
	NewCartUsecase,
	NewAddressUsecase,
	NewOrderUsecase,
	NewAdminUsecase,
)
