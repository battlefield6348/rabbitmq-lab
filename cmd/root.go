package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "rabbitmq-lab",
	Short: "RabbitMQ Golang 學習實驗室",
	Long:  "這是一個透過實作來學習 RabbitMQ 各種模式的專案。",
}

// Execute 將根指令執行起來
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
