package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/confpath"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
)

var (
	flagconf string
	flagenv  string
)

func init() {
	flag.StringVar(&flagconf, "conf", "./config", "config directory, eg: -conf ./config")
	flag.StringVar(&flagenv, "e", "", "env shorthand (Gin parity): local, prod, integration â†?config/{env}")
	rootCmd.PersistentFlags().StringVar(&flagenv, "env", "", "alias for -e")
}

func main() {
	flag.Parse()
	confDir := confpath.Resolve(flagconf, flagenv)
	if flagenv != "" {
		fmt.Printf("using config env %q â†?%s\n", flagenv, confDir)
	}

	logger := log.NewStdLogger(os.Stdout)
	c := config.New(config.WithSource(file.NewSource(confDir)))
	defer c.Close()
	if err := c.Load(); err != nil {
		panic(err)
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	cleanup, err := initTaskApp(bc.GetData(), logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	crawlerUC := biz.NewCrawlerUsecase(bc.GetApp())
	rootCmd.AddCommand(newSavePageDataCmd(crawlerUC))
	rootCmd.AddCommand(newSavePageDataCronCmd(crawlerUC))

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
