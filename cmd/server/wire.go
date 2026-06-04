//go:build wireinject
// +build wireinject

//go:generate wire
package main

import (
	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	"github.com/JasonMetal/kratos-develop-template/internal/data"
	"github.com/JasonMetal/kratos-develop-template/internal/server"
	"github.com/JasonMetal/kratos-develop-template/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/wire"
)

// initApp initializes the Kratos application.
func initApp(*conf.Server, *conf.Data, *conf.App, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		newAppWithCleanup,
	))
}

func newAppWithCleanup(logger log.Logger, hs *http.Server, gs *grpc.Server, cleanup func()) (*kratos.App, func(), error) {
	return newApp(logger, hs, gs), cleanup, nil
}
