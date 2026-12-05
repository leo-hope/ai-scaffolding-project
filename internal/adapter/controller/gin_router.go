package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RouteRegistrar contributes a set of routes to the API router.
type RouteRegistrar interface {
	RegisterRoutes(*gin.RouterGroup)
}

// NewRouter registers every HTTP endpoint exposed by this service.
func NewRouter(modules ...RouteRegistrar) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", health)
	v1 := router.Group("/v1")
	for _, module := range modules {
		module.RegisterRoutes(v1)
	}
	return router
}

func health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}
