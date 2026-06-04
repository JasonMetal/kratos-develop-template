package main

import (
	"github.com/JasonMetal/kratos-develop-template/internal/biz"

	"github.com/spf13/cobra"
)

func newSavePageDataCmd(uc *biz.CrawlerUsecase) *cobra.Command {
	return &cobra.Command{
		Use:   "savePageData",
		Short: "爬数据入库（单次 GetAllTagsData�?,
		Long:  "�?gin-develop-template �?savePageData 一致：只跑 GetAllTagsData，不执行 shell/cron",
		RunE: func(cmd *cobra.Command, args []string) error {
			return uc.RunSavePageData(cmd.Context())
		},
	}
}
