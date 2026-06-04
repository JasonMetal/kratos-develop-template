package biz

import (
	"github.com/google/wire"
)

// ProviderSet is the business logic providers for wire.
var ProviderSet = wire.NewSet(
	NewSiteUseCase,
	NewKafkaUseCase,
	NewRabbitMQUseCase,
	NewAuthUsecase,
	NewRsaUsecase,
)
