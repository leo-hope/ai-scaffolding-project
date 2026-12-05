package bootstrap

import (
	"fmt"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller"
	ordercontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/order"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal/repo"
	"gorm.io/gorm"
)

type orderModule struct{}

func (orderModule) Migrate(db *gorm.DB) error {
	if err := repo.AutoMigrateOrder(db); err != nil {
		return fmt.Errorf("migrate orders: %w", err)
	}
	return nil
}

func (orderModule) Routes(db *gorm.DB) controller.RouteRegistrar {
	orderRepository := repo.NewGormOrderRepository(db)
	productRepository := repo.NewGormProductRepository(db)
	return ordercontroller.New(
		orderapp.NewCreateService(orderRepository, productRepository),
		orderapp.NewGetService(orderRepository),
		orderapp.NewListService(orderRepository),
		orderapp.NewUpdateService(orderRepository, productRepository),
	)
}
