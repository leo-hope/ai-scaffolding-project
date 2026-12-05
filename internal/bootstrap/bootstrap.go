// Package bootstrap owns the application's concrete dependency wiring.
package bootstrap

import (
	"context"
	"fmt"
	"net/http"

	"github.com/your-org/ai-scaffolding-project/config"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller"
	ordercontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/order"
	productcontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/product"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal/repo"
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
	orderRepository := repo.NewGormOrderRepository(db)
	productRepository := repo.NewGormProductRepository(db)

	orders := ordercontroller.New(
		orderapp.NewCreateService(orderRepository, productRepository),
		orderapp.NewGetService(orderRepository),
		orderapp.NewListService(orderRepository),
		orderapp.NewUpdateService(orderRepository, productRepository),
	)
	products := productcontroller.New(productapp.NewService(productRepository))
	return controller.NewRouter(orders, products)
}

func migrate(db *gorm.DB) error {
	if err := repo.AutoMigrateOrder(db); err != nil {
		return fmt.Errorf("migrate orders: %w", err)
	}
	if err := repo.AutoMigrateProduct(db); err != nil {
		return fmt.Errorf("migrate products: %w", err)
	}
	return nil
}
