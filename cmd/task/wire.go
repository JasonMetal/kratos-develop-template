//go:build wireinject
// +build wireinject

//go:generate wire
package main

import (
	"kratos-develop-template/internal/conf"
	"kratos-develop-template/internal/data"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

func initTaskApp(*conf.Data, log.Logger) (func(), error) {
	panic(wire.Build(
		data.NewDB,
		data.NewRedis,
		data.NewKafkaProducer,
		data.NewRabbitMQProducer,
		data.NewCleanup,
	))
}
