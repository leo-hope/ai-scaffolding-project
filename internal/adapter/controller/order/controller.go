// Package order contains HTTP handlers for order endpoints.
package order

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller/httputil"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	"github.com/your-org/ai-scaffolding-project/internal/application/pagination"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type Controller struct {
	createService orderapp.CreateService
	getService    orderapp.GetService
	listService   orderapp.ListService
	updateService orderapp.UpdateService
}

func New(create orderapp.CreateService, get orderapp.GetService, list orderapp.ListService, update orderapp.UpdateService) Controller {
	return Controller{createService: create, getService: get, listService: list, updateService: update}
}

func (c Controller) RegisterRoutes(routes *gin.RouterGroup) {
	routes.POST("/orders", c.handleCreate)
	routes.GET("/orders", c.handleList)
	routes.GET("/orders/:id", c.handleGet)
	routes.PUT("/orders/:id", c.handleUpdate)
}

type createBody struct {
	UserID    string `json:"userId" binding:"required"`
	ProductID string `json:"productId" binding:"required"`
}

func (c Controller) handleCreate(ctx *gin.Context) {
	var body createBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "userId and productId are required"})
		return
	}
	response, err := c.Create(ctx.Request.Context(), strings.TrimSpace(body.UserID), strings.TrimSpace(body.ProductID))
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

func (c Controller) handleGet(ctx *gin.Context) {
	response, err := c.Get(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c Controller) handleUpdate(ctx *gin.Context) {
	var body createBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "userId and productId are required"})
		return
	}
	response, err := c.Update(ctx.Request.Context(), ctx.Param("id"), strings.TrimSpace(body.UserID), strings.TrimSpace(body.ProductID))
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c Controller) handleList(ctx *gin.Context) {
	page, err := httputil.ParsePageQuery(ctx, "page", pagination.DefaultPage)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pageSize, err := httputil.ParsePageQuery(ctx, "pageSize", pagination.DefaultPageSize)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := c.List(ctx.Request.Context(), orderapp.ListRequest{Page: page, PageSize: pageSize})
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c Controller) Create(ctx context.Context, userID, productID string) (assembler.OrderResponse, error) {
	order, err := c.createService.Create(ctx, orderapp.CreateRequest{UserID: userID, ProductID: productID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}

func (c Controller) Get(ctx context.Context, id string) (assembler.OrderResponse, error) {
	order, err := c.getService.Get(ctx, id)
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}

func (c Controller) Update(ctx context.Context, id, userID, productID string) (assembler.OrderResponse, error) {
	order, err := c.updateService.Update(ctx, orderapp.UpdateRequest{ID: id, UserID: userID, ProductID: productID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}

func (c Controller) List(ctx context.Context, request orderapp.ListRequest) (assembler.OrderPageResponse, error) {
	result, err := c.listService.List(ctx, request)
	if err != nil {
		return assembler.OrderPageResponse{}, err
	}
	return assembler.ToOrderPageResponse(result.Items, result.Total, result.Page, result.PageSize, result.TotalPages), nil
}

func writeError(ctx *gin.Context, err error) {
	if errors.Is(err, orderdomain.ErrOrderNotFound) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, orderdomain.ErrInvalidOrder) || errors.Is(err, productdomain.ErrProductNotFound) || errors.Is(err, productdomain.ErrProductDisabled) {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, pagination.ErrPageOutOfRange) || errors.Is(err, pagination.ErrPageSizeOutOfRange) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
