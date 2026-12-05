// Package config owns static configuration and dynamic configuration bootstrap.
package config

import (
	"fmt"
	"os"
)

// Config is the application configuration shared by all layers.
type Config struct {
	ServiceName string
	Environment string
	HTTPAddress string
	Nacos       NacosConfig
}

// NacosConfig contains the connection information required by a Nacos client.
type NacosConfig struct {
	Address   string
	Namespace string
	DataID    string
	Group     string
}

var current = Config{ServiceName: "ai-scaffolding-project", Environment: "local", HTTPAddress: ":8080"}

// InitConfig loads static configuration. Replace environment reads with your config provider as needed.
func InitConfig() error {
	if value := os.Getenv("APP_NAME"); value != "" {
		current.ServiceName = value
	}
	if value := os.Getenv("APP_ENV"); value != "" {
		current.Environment = value
	}
	if value := os.Getenv("HTTP_ADDR"); value != "" {
		current.HTTPAddress = value
	}
	return nil
}

// Current returns a copy of the current static configuration.
func Current() Config { return current }

// Validate verifies configuration required before connecting to external config services.
func (c Config) Validate() error {
	if c.ServiceName == "" {
		return fmt.Errorf("config: service name is required")
	}
	if c.HTTPAddress == "" {
		return fmt.Errorf("config: HTTP address is required")
	}
	return nil
}
