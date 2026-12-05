// Package bootstrap owns the application's concrete dependency wiring.
package bootstrap

import (
	"context"
	"net/http"

	"github.com/your-org/ai-scaffolding-project/config"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal"
	"gorm.io/gorm"
)

// Application contains the runtime dependencies managed by the composition root.
type Application struct {
	Handler http.Handler
	close   func() error
}

// New opens infrastructure dependencies and assembles the HTTP application.
func New(ctx context.Context, database config.DatabaseConfig) (*Application, error) {
	db, closeDB, err := dal.OpenMySQL(ctx, database)
	if err != nil {
		return nil, err
	}
	if database.AutoMigrate {
		if err := migrate(db); err != nil {
			_ = closeDB()
			return nil, err
		}
	}
	return &Application{Handler: NewHandler(db), close: closeDB}, nil
}

// Close releases infrastructure resources opened by New.
func (a *Application) Close() error {
	if a == nil || a.close == nil {
		return nil
	}
	return a.close()
}

// NewHandler assembles business repositories, services, controllers, and routes.
// It accepts an existing DB to make route wiring independently testable.
func NewHandler(db *gorm.DB) http.Handler {
	registeredModules := modules()
	routes := make([]controller.RouteRegistrar, 0, len(registeredModules))
	for _, module := range registeredModules {
		routes = append(routes, module.Routes(db))
	}
	return controller.NewRouter(routes...)
}

func migrate(db *gorm.DB) error {
	for _, module := range modules() {
		if err := module.Migrate(db); err != nil {
			return err
		}
	}
	return nil
}
