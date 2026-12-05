// Package dal owns shared database initialization.
package dal

import (
	"context"
	"fmt"

	"github.com/your-org/ai-scaffolding-project/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// OpenMySQL opens, configures, and verifies the shared MySQL connection pool.
func OpenMySQL(ctx context.Context, cfg config.DatabaseConfig) (*gorm.DB, func() error, error) {
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}

	db, err := gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
	if err != nil {
		return nil, nil, fmt.Errorf("open mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get mysql pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, nil, fmt.Errorf("ping mysql: %w", err)
	}
	return db, sqlDB.Close, nil
}
