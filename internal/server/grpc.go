package server

import (
	authpb "github.com/JasonMetal/kratos-develop-template/api/auth/v1"
	hellopb "github.com/JasonMetal/kratos-develop-template/api/hello/v1"
	kafkapb "github.com/JasonMetal/kratos-develop-template/api/kafka/v1"
	rsapb "github.com/JasonMetal/kratos-develop-template/api/rsa/v1"
	rabbitmqpb "github.com/JasonMetal/kratos-develop-template/api/rabbitmq/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	"github.com/JasonMetal/kratos-develop-template/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer creates a new gRPC server.
func NewGRPCServer(
	c *conf.Server,
	logger log.Logger,
	hello *service.HelloService,
	kafka *service.KafkaService,
	rabbitmq *service.RabbitMQService,
	auth *service.AuthService,
	rsa *service.RsaService,
) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			logging.Server(logger),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}

	srv := grpc.NewServer(opts...)
	hellopb.RegisterHelloServer(srv, hello)
	kafkapb.RegisterKafkaServer(srv, kafka)
	rabbitmqpb.RegisterRabbitMQServer(srv, rabbitmq)
	authpb.RegisterAuthServer(srv, auth)
	rsapb.RegisterRsaServer(srv, rsa)
	return srv
}
