package service

import (
	"github.com/google/wire"
)

// ProviderSet is the service providers for wire.
var ProviderSet = wire.NewSet(
	NewHelloService,
	NewKafkaService,
	NewRabbitMQService,
	NewAuthService,
	NewRsaService,
)
