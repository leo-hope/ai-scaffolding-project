// Package product contains HTTP handlers for product endpoints.
package product

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller/httputil"
	"github.com/your-org/ai-scaffolding-project/internal/application/pagination"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type Controller struct{ service productapp.Service }

func New(service productapp.Service) Controller {
	return Controller{service: service}
}

func (c Controller) RegisterRoutes(routes *gin.RouterGroup) {
	routes.POST("/products", c.handleCreate)
	routes.GET("/products", c.handleList)
	routes.GET("/products/:id", c.handleGet)
	routes.PUT("/products/:id", c.handleUpdate)
	routes.DELETE("/products/:id", c.handleDelete)
}

type createBody struct {
	ShopID string `json:"shopId" binding:"required"`
	Name   string `json:"name"`
	Price  int64  `json:"price"`
	Status string `json:"status"`
}

type updateBody struct {
	Name   string `json:"name"`
	Price  int64  `json:"price"`
	Status string `json:"status"`
}

func (c Controller) handleCreate(ctx *gin.Context) {
	var body createBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid product request"})
		return
	}
	status := productdomain.Status(strings.TrimSpace(body.Status))
	if status == "" {
		status = productdomain.StatusEnabled
	}
	product, err := c.service.Create(ctx.Request.Context(), productapp.CreateRequest{ShopID: strings.TrimSpace(body.ShopID), Name: body.Name, Price: body.Price, Status: status})
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, assembler.ToProductResponse(product))
}

func (c Controller) handleGet(ctx *gin.Context) {
	product, err := c.service.Get(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, assembler.ToProductResponse(product))
}

func (c Controller) handleUpdate(ctx *gin.Context) {
	var body updateBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid product request"})
		return
	}
	product, err := c.service.Update(ctx.Request.Context(), productapp.UpdateRequest{
		ID:     ctx.Param("id"),
		Name:   body.Name,
		Price:  body.Price,
		Status: productdomain.Status(strings.TrimSpace(body.Status)),
	})
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, assembler.ToProductResponse(product))
}

func (c Controller) handleDelete(ctx *gin.Context) {
	if err := c.service.Disable(ctx.Request.Context(), ctx.Param("id")); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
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
	result, err := c.service.List(ctx.Request.Context(), productapp.ListRequest{Page: page, PageSize: pageSize})
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, assembler.ToProductPageResponse(result.Items, result.Total, result.Page, result.PageSize, result.TotalPages))
}

func writeError(ctx *gin.Context, err error) {
	if errors.Is(err, productdomain.ErrProductNotFound) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, productdomain.ErrInvalidProduct) {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, pagination.ErrPageOutOfRange) || errors.Is(err, pagination.ErrPageSizeOutOfRange) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
