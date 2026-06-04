package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/confpath"
	pkgotel "github.com/JasonMetal/kratos-develop-template/internal/pkg/otel"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/shutdown"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/shutdown/posixsignal"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string
	// Flagconfig is the config flag.
	Flagconfig string
	// Flagenv is the Gin-style env shorthand (local, prod, integration).
	Flagenv string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&Flagconfig, "conf", "./configs", "config directory, eg: -conf ./configs")
	flag.StringVar(&Flagenv, "e", "", "env shorthand: local, prod, integration → config/{env}")
}

func newApp(logger log.Logger, hs *http.Server, gs *grpc.Server) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Server(
			hs,
			gs,
		),
		kratos.Logger(logger),
	)
}

func main() {
	flag.Parse()

	serviceName := Name
	if serviceName == "" {
		serviceName = "kratos-develop-template"
	}
	shutdownOTel := pkgotel.MustSetup(serviceName)

	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"trace.id", tracing.TraceID(),
		"span.id", tracing.SpanID(),
		"service.id", id,
		"service.name", serviceName,
	)

	// ─── Graceful Shutdown ─────────────────────────────────────
	// Extracted from operations project: shutdown + posixsignal.
	// Listens for SIGINT/SIGTERM, runs all callbacks in parallel,
	// then exits cleanly. Errors are logged via the error handler.
	gs := shutdown.New()
	gs.AddShutdownManager(posixsignal.NewPosixSignalManager())
	gs.SetErrorHandler(shutdown.ErrorFunc(func(err error) {
		log.NewHelper(logger).Errorf("shutdown error: %v", err)
	}))
	if err := gs.Start(); err != nil {
		panic(err)
	}
	// ───────────────────────────────────────────────────────────

	confDir := confpath.Resolve(Flagconfig, Flagenv)
	if Flagenv != "" {
		fmt.Printf("using config env %q ??%s\n", Flagenv, confDir)
	}
	c := config.New(
		config.WithSource(
			file.NewSource(confDir),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	app, cleanup, err := initApp(bc.GetServer(), bc.GetData(), bc.GetApp(), logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// Register cleanup as a shutdown callback
	gs.AddShutdownCallback(shutdown.ShutdownFunc(func(string) error {
		cleanup()
		shutdownOTel()
		return nil
	}))

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
