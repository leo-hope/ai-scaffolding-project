package bootstrap

import (
	"fmt"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller"
	productcontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/product"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal/repo"
	"gorm.io/gorm"
)

type productModule struct{}

func (productModule) Migrate(db *gorm.DB) error {
	if err := repo.AutoMigrateProduct(db); err != nil {
		return fmt.Errorf("migrate products: %w", err)
	}
	return nil
}

func (productModule) Routes(db *gorm.DB) controller.RouteRegistrar {
	productRepository := repo.NewGormProductRepository(db)
	return productcontroller.New(productapp.NewService(productRepository))
}
