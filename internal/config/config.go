package config

// Config stores the application's configuration
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
}

// ServerConfig stores server-related configuration
type ServerConfig struct {
    Port string `mapstructure:"port"`
}

// DatabaseConfig stores database-related configuration
type DatabaseConfig struct {
    Source string `mapstructure:"source"`
}
