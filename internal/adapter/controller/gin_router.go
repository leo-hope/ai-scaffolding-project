package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	"github.com/your-org/ai-scaffolding-project/internal/application/pagination"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

// NewRouter registers every HTTP endpoint exposed by this service.
func NewRouter(createOrder CreateOrderController, getOrder GetOrderController, listOrders ListOrdersController, updateOrder UpdateOrderController, products ProductController) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", health)
	v1 := router.Group("/v1")
	v1.POST("/orders", createOrder.handleCreate)
	v1.GET("/orders", listOrders.handleList)
	v1.GET("/orders/:id", getOrder.handleGet)
	v1.PUT("/orders/:id", updateOrder.handleUpdate)
	v1.POST("/products", products.handleCreate)
	v1.GET("/products", products.handleList)
	v1.GET("/products/:id", products.handleGet)
	v1.PUT("/products/:id", products.handleUpdate)
	v1.DELETE("/products/:id", products.handleDelete)
	return router
}

func health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type createOrderBody struct {
	UserID    string `json:"userId" binding:"required"`
	ProductID string `json:"productId" binding:"required"`
}

func (c CreateOrderController) handleCreate(ctx *gin.Context) {
	var body createOrderBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "userId and productId are required"})
		return
	}

	response, err := c.Handle(ctx.Request.Context(), strings.TrimSpace(body.UserID), strings.TrimSpace(body.ProductID))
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

func (c UpdateOrderController) handleUpdate(ctx *gin.Context) {
	var body createOrderBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "userId and productId are required"})
		return
	}

	response, err := c.Handle(ctx.Request.Context(), ctx.Param("id"), strings.TrimSpace(body.UserID), strings.TrimSpace(body.ProductID))
	if err != nil {
		writeOrderError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c ListOrdersController) handleList(ctx *gin.Context) {
	page, err := parsePageQuery(ctx, "page", pagination.DefaultPage)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pageSize, err := parsePageQuery(ctx, "pageSize", pagination.DefaultPageSize)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.Handle(ctx.Request.Context(), orderapp.ListRequest{Page: page, PageSize: pageSize})
	if err != nil {
		writeOrderError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func parsePageQuery(ctx *gin.Context, name string, defaultValue int) (int, error) {
	value, found := ctx.GetQuery(name)
	if !found {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return parsed, nil
}

func writeOrderError(ctx *gin.Context, err error) {
	if errors.Is(err, orderdomain.ErrOrderNotFound) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, orderdomain.ErrInvalidOrder) {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, productdomain.ErrProductNotFound) || errors.Is(err, productdomain.ErrProductDisabled) {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, pagination.ErrPageOutOfRange) || errors.Is(err, pagination.ErrPageSizeOutOfRange) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
