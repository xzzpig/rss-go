package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "rss-go",
	Short: "A configurable RSS feed generation service",
	Long: `RSS-GO is a flexible RSS feed generation service that can create RSS feeds 
for websites that don't offer native RSS support.

Key features:
  - Plugin system to support various websites
  - Configurable feeds with transformers
  - Multiple output formats (RSS, Atom, JSON)
  - Caching support to improve performance
  - Multiple backend HTTP client options`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
