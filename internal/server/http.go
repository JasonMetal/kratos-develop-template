package server

import (
	authpb "github.com/JasonMetal/kratos-develop-template/api/auth/v1"
	hellopb "github.com/JasonMetal/kratos-develop-template/api/hello/v1"
	kafkapb "github.com/JasonMetal/kratos-develop-template/api/kafka/v1"
	rsapb "github.com/JasonMetal/kratos-develop-template/api/rsa/v1"
	rabbitmqpb "github.com/JasonMetal/kratos-develop-template/api/rabbitmq/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	"github.com/JasonMetal/kratos-develop-template/internal/middleware"
	"github.com/JasonMetal/kratos-develop-template/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer creates a new HTTP server.
func NewHTTPServer(
	c *conf.Server,
	app *conf.App,
	logger log.Logger,
	hello *service.HelloService,
	kafka *service.KafkaService,
	rabbitmq *service.RabbitMQService,
	auth *service.AuthService,
	rsa *service.RsaService,
) *http.Server {
	var opts = []http.ServerOption{
		http.Filter(trailingSlashFilter),
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			logging.Server(logger),
			middleware.ParseUserInfo(),
			middleware.CheckUserAuth(),
		),
	}
	RegisterResponseEncoder(&opts)

	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}

	srv := http.NewServer(opts...)
	hellopb.RegisterHelloHTTPServer(srv, hello)
	kafkapb.RegisterKafkaHTTPServer(srv, kafka)
	rabbitmqpb.RegisterRabbitMQHTTPServer(srv, rabbitmq)
	RegisterPing(srv)

	domainMark := ""
	if app != nil && app.Auth != nil {
		domainMark = app.Auth.DomainMark
	}
	if domainMarkEnabled(domainMark) {
		RegisterDomainMarkRoutes(srv, domainMark, auth, rsa)
	} else {
		authpb.RegisterAuthHTTPServer(srv, auth)
		rsapb.RegisterRsaHTTPServer(srv, rsa)
		RegisterRsaDownload(srv, rsa)
	}
	return srv
}
