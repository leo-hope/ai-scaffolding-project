// Package config owns static configuration and dynamic configuration bootstrap.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config is the application configuration shared by all layers.
type Config struct {
	ServiceName string
	Environment string // local
	HTTPAddress string // :8080
	Database    DatabaseConfig
	Nacos       NacosConfig
}

// DatabaseConfig contains the MySQL settings used by infrastructure repositories.
type DatabaseConfig struct {
	MySQLDSN    string
	AutoMigrate bool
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
	if err := loadLocalEnv(".env.local"); err != nil {
		return err
	}
	if value := os.Getenv("APP_NAME"); value != "" {
		current.ServiceName = value
	}
	if value := os.Getenv("APP_ENV"); value != "" {
		current.Environment = value
	}
	if value := os.Getenv("HTTP_ADDR"); value != "" {
		current.HTTPAddress = value
	}
	current.Database.MySQLDSN = strings.TrimSpace(os.Getenv("MYSQL_DSN"))
	current.Database.AutoMigrate = current.Environment == "local"
	if value := os.Getenv("DB_AUTO_MIGRATE"); value != "" {
		autoMigrate, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("config: parse DB_AUTO_MIGRATE: %w", err)
		}
		current.Database.AutoMigrate = autoMigrate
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

// Validate verifies that MySQL configuration is available before opening a connection.
func (c DatabaseConfig) Validate() error {
	if c.MySQLDSN == "" {
		return errors.New("config: MYSQL_DSN is required")
	}
	return nil
}

func loadLocalEnv(path string) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("config: open %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" {
			return fmt.Errorf("config: invalid %s entry at line %d", path, lineNumber)
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), "\"")
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("config: set %s: %w", key, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("config: read %s: %w", path, err)
	}
	return nil
}
