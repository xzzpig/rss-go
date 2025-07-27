package config_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/spf13/viper"
	"github.com/xzzpig/rss-go/internal/config"
)

func TestMain(m *testing.M) {
	workDir := os.Getenv("WORKSPACE_DIR")
	if workDir == "" {
		return
	}
	os.Chdir(workDir)
	m.Run()
}

func TestLoadConfig(t *testing.T) {
	cfg, err := config.LoadConfig(viper.New())
	if err != nil {
		t.Fatal(err)
	}
	j, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(j))
}
