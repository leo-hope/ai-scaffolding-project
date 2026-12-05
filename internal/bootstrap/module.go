package bootstrap

import (
	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller"
	"gorm.io/gorm"
)

// module is a business unit's explicit contribution to the application composition root.
type module interface {
	Migrate(*gorm.DB) error
	Routes(*gorm.DB) controller.RouteRegistrar
}

func modules() []module {
	return []module{orderModule{}, productModule{}}
}
