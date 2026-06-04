package main

import (
	"fmt"
	"os"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/confpath"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
)

func init() {
	// Register flags on rootCmd so cobra recognizes them
	rootCmd.PersistentFlags().StringVarP(&flagconf, "conf", "c", "./configs", "config directory, eg: -conf ./configs")
	rootCmd.PersistentFlags().StringVarP(&flagenv, "e", "e", "", "env shorthand (Gin parity): local, prod, integration → config/{env}")
	rootCmd.PersistentFlags().StringVar(&flagenv, "env", "", "alias for -e")

	// Register subcommands
	rootCmd.AddCommand(newSavePageDataCmd())
	rootCmd.AddCommand(newSavePageDataCronCmd())
}

func main() {
	// Normalize go-style flags to cobra format before cobra parses.
	// Cobra treats -conf as -c + "onfig", so we convert -conf → --conf upfront.
	args := make([]string, 0, len(os.Args)-1)
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "-conf" {
			arg = "--conf"
		}
		args = append(args, arg)
	}

	// If no subcommand provided, default to savePageData
	hasSubcommand := false
	for _, arg := range args {
		if arg == "savePageData" || arg == "savePageDataCron" || arg == "completion" || arg == "help" {
			hasSubcommand = true
			break
		}
	}
	if !hasSubcommand {
		args = append(args, "savePageData")
	}

	os.Args = append([]string{os.Args[0]}, args...)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// loadBootstrap loads config and returns bootstrap + cleanup function.
// Subcommands should call this in their RunE.
func loadBootstrap() (*conf.Bootstrap, func(), error) {
	confDir := confpath.Resolve(flagconf, flagenv)
	if flagenv != "" {
		fmt.Printf("using config env %q → %s\n", flagenv, confDir)
	}

	logger := log.NewStdLogger(os.Stdout)
	c := config.New(config.WithSource(file.NewSource(confDir)))
	if err := c.Load(); err != nil {
		c.Close()
		return nil, nil, err
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		c.Close()
		return nil, nil, err
	}

	cleanup, err := initTaskApp(bc.GetData(), logger)
	if err != nil {
		c.Close()
		return nil, nil, err
	}

	fullCleanup := func() {
		cleanup()
		c.Close()
	}

	return &bc, fullCleanup, nil
}

// createCrawlerUsecase is called by subcommands after loading config.
func createCrawlerUsecase(bc *conf.Bootstrap) *biz.CrawlerUsecase {
	return biz.NewCrawlerUsecase(bc.GetApp())
}
