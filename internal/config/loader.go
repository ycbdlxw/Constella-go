package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// LoadConfig loads and parses the configuration file
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	// Get the path to the executable
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exePath := filepath.Dir(exe)

	// For macOS .app bundle, the resources are in a different directory
	// Contents/Resources, relative to the executable in Contents/MacOS
	resourcesPath := filepath.Join(exePath, "..", "Resources")

	// Add search paths
	viper.AddConfigPath(".") // For development: current directory
	viper.AddConfigPath(exePath) // For deployed executable's directory
	viper.AddConfigPath(resourcesPath) // For .app bundle

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	// Make the database path relative to the executable
	if !filepath.IsAbs(config.Database.Source) {
		config.Database.Source = filepath.Join(exePath, config.Database.Source)

		// Also check the resources path for the database
		resourcesDBPath := filepath.Join(resourcesPath, filepath.Base(config.Database.Source))
		if _, err := os.Stat(resourcesDBPath); err == nil {
			config.Database.Source = resourcesDBPath
		}
	}


	return &config, nil
}
