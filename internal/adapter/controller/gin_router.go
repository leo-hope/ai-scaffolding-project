package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// NewRouter registers every HTTP endpoint exposed by this service.
func NewRouter(createOrder CreateOrderController) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", health)
	v1 := router.Group("/v1")
	v1.POST("/orders", createOrder.handleCreate)
	return router
}

func health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type createOrderBody struct {
	UserID string `json:"userId" binding:"required"`
}

func (c CreateOrderController) handleCreate(ctx *gin.Context) {
	var body createOrderBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	response, err := c.Handle(ctx.Request.Context(), strings.TrimSpace(body.UserID))
	if err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, response)
}
