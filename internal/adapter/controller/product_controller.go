package controller

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	"github.com/your-org/ai-scaffolding-project/internal/application/pagination"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type ProductController struct{ service productapp.Service }

func NewProductController(service productapp.Service) ProductController {
	return ProductController{service: service}
}

type productBody struct {
	Name   string `json:"name"`
	Price  int64  `json:"price"`
	Status string `json:"status"`
}

func (c ProductController) handleCreate(ctx *gin.Context) {
	var body productBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid product request"})
		return
	}
	status := productdomain.Status(strings.TrimSpace(body.Status))
	if status == "" {
		status = productdomain.StatusEnabled
	}
	product, err := c.service.Create(ctx.Request.Context(), productapp.CreateRequest{Name: body.Name, Price: body.Price, Status: status})
	if err != nil {
		writeProductError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, assembler.ToProductResponse(product))
}

func (c ProductController) handleGet(ctx *gin.Context) {
	product, err := c.service.Get(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		writeProductError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, assembler.ToProductResponse(product))
}

func (c ProductController) handleUpdate(ctx *gin.Context) {
	var body productBody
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
		writeProductError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, assembler.ToProductResponse(product))
}

func (c ProductController) handleDelete(ctx *gin.Context) {
	if err := c.service.Disable(ctx.Request.Context(), ctx.Param("id")); err != nil {
		writeProductError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (c ProductController) handleList(ctx *gin.Context) {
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
	result, err := c.service.List(ctx.Request.Context(), productapp.ListRequest{Page: page, PageSize: pageSize})
	if err != nil {
		writeProductError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, assembler.ToProductPageResponse(result.Items, result.Total, result.Page, result.PageSize, result.TotalPages))
}

func writeProductError(ctx *gin.Context, err error) {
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
