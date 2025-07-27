package cmd

import (
	"github.com/spf13/cobra"
	"github.com/xzzpig/rss-go/internal/app"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Launch the server",
	RunE: func(cmd *cobra.Command, args []string) error {
		app, err := app.NewApp()
		if err != nil {
			return err
		}

		// 服务启动后会在内部处理信号量并退出
		app.Serve()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
