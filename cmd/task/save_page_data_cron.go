package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

func newSavePageDataCronCmd() *cobra.Command {
	var daemon bool
	cmd := &cobra.Command{
		Use:   "savePageDataCron",
		Short: "爬数据入库",
		Long:  "抓取并入库（单次运行）。--daemon 与 gin crawlerLogic 一样按 cron 循环",
		RunE: func(cmd *cobra.Command, args []string) error {
			bc, cleanup, err := loadBootstrap()
			if err != nil {
				return err
			}
			defer cleanup()

			uc := createCrawlerUsecase(bc)
			if daemon {
				ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
				defer stop()
				return uc.RunSavePageDataCronDaemon(ctx)
			}
			return uc.RunSavePageDataCron(cmd.Context())
		},
	}
	cmd.Flags().BoolVar(&daemon, "daemon", false, "run cron scheduler until interrupted")
	return cmd
}
