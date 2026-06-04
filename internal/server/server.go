package server

import (
	"github.com/google/wire"
)

// ProviderSet is the server providers for wire.
var ProviderSet = wire.NewSet(
	NewHTTPServer,
	NewGRPCServer,
)
