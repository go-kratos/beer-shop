package server

import (
	"github.com/go-kratos/beer-shop/pkg/authjwt"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewHTTPServer, NewGRPCServer, authjwt.NewManager)
