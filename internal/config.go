package internal

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

func SetupConfig() {
	viper.SetConfigName("taskman")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME")
	viper.SetDefault("priority", "medium")
	viper.SetDefault("file", filepath.Join(os.Getenv("HOME"), ".taskman.json"))

	viper.ReadInConfig()
}
