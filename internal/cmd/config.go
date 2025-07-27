package cmd

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/invopop/jsonschema"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/xzzpig/rss-go/internal/app"
	"github.com/xzzpig/rss-go/internal/config"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage Config",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var configSchemaCmd = &cobra.Command{
	Use:  "schema",
	Long: "Print the config schema",
	RunE: func(cmd *cobra.Command, args []string) error {
		reflector := jsonschema.Reflector{
			RequiredFromJSONSchemaTags: true,
			Mapper: func(t reflect.Type) *jsonschema.Schema {
				switch t {
				case reflect.TypeOf(time.Duration(0)):
					return &jsonschema.Schema{
						Title: "time.Duration",
						OneOf: []*jsonschema.Schema{
							{Type: "string"},
							{Type: "number"},
						},
					}
				case reflect.TypeOf(language.Tag{}):
					return &jsonschema.Schema{
						Title:    "language",
						Type:     "string",
						Examples: []any{"en", "zh"},
					}
				}
				return nil
			},
		}
		schema := reflector.Reflect(&config.Config{})
		format := cmd.Flag("format").Value.String()
		switch format {
		case "json":
			j, err := json.Marshal(schema)
			if err != nil {
				return err
			}
			fmt.Println(string(j))
		case "yaml":
			y, err := yaml.Marshal(schema)
			if err != nil {
				return err
			}
			fmt.Println(string(y))
		}
		return nil
	},
}

var configValidCmd = &cobra.Command{
	Use:  "valid",
	Long: "Validate the config",
	RunE: func(cmd *cobra.Command, args []string) error {
		config, err := config.LoadConfig(viper.New())
		if err != nil {
			return err
		}
		err = app.ValidConfig(config)
		if err != nil {
			return err
		}
		return nil
	},
}

var configShowCmd = &cobra.Command{
	Use:  "show",
	Long: "Show the config in use",
	RunE: func(cmd *cobra.Command, args []string) error {
		config, err := config.LoadConfig(viper.New())
		if err != nil {
			return err
		}
		j, err := json.Marshal(config)
		if err != nil {
			return err
		}
		fmt.Println(string(j))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	configCmd.AddCommand(configSchemaCmd)
	configSchemaCmd.Flags().StringP("format", "f", "json", "The format of the schema")

	configCmd.AddCommand(configValidCmd)

	configCmd.AddCommand(configShowCmd)
}
