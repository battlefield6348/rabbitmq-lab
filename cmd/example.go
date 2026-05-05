package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(exampleCmd)
}

var exampleCmd = &cobra.Command{
	Use:   "example",
	Short: "範例指令",
	Run: func(cmd *cobra.Command, args []string) {
		// 這裡可以放您的程式碼邏輯
		fmt.Println("範例")
	},
}
