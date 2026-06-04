package main

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "kratos-task",
	Short: "Kratos develop template CLI tasks",
	Long:  "Scheduled / batch tasks migrated from gin-develop-template.",
}
