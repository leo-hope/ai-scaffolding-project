package controller

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

// NewRouter registers every HTTP endpoint exposed by this service.
func NewRouter(createOrder CreateOrderController, getOrder GetOrderController) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", health)
	v1 := router.Group("/v1")
	v1.POST("/orders", createOrder.handleCreate)
	v1.GET("/orders/:id", getOrder.handleGet)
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
		writeOrderError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

func (c GetOrderController) handleGet(ctx *gin.Context) {
	response, err := c.Handle(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		writeOrderError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func writeOrderError(ctx *gin.Context, err error) {
	if errors.Is(err, domain.ErrOrderNotFound) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, domain.ErrInvalidOrder) {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
