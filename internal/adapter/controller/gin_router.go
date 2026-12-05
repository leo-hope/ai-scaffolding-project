package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	ordercontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/order"
	productcontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/product"
)

// NewRouter registers every HTTP endpoint exposed by this service.
func NewRouter(orders ordercontroller.Controller, products productcontroller.Controller) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", health)
	v1 := router.Group("/v1")
	orders.RegisterRoutes(v1)
	products.RegisterRoutes(v1)
	return router
}

func health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}
