package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/your-org/ai-scaffolding-project/internal/infra/dal/repo"

	"github.com/gin-gonic/gin"
	ordercontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/order"
	productcontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/product"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

func TestNewRouter_Health(t *testing.T) {
	router, _ := testRouter()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), `{"status":"ok"}`; got != want {
		t.Fatalf("body = %s, want %s", got, want)
	}
}

func TestNewRouter_CreateOrder(t *testing.T) {
	router, _ := testRouter()
	request := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(`{"userId":"user-123","items":[{"productId":"product-enabled","quantity":2},{"productId":"product-enabled-2","quantity":1}]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusCreated, response.Body.String())
	}

	var created struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		ShopID      string `json:"shopId"`
		TotalAmount int64  `json:"totalAmount"`
		Items       []struct {
			ID          int64     `json:"id"`
			ProductID   string    `json:"productId"`
			Quantity    int64     `json:"quantity"`
			TotalAmount int64     `json:"totalAmount"`
			CreatedAt   time.Time `json:"createdAt"`
			UpdatedAt   time.Time `json:"updatedAt"`
		} `json:"items"`
		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.UpdatedAt.IsZero() {
		t.Fatal("created order updatedAt must be populated")
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("created order createdAt must be populated")
	}
	if created.TotalAmount != 450 {
		t.Fatalf("totalAmount = %d, want 450", created.TotalAmount)
	}
	if created.Title != "Product" || created.ShopID != "shop-1" {
		t.Fatalf("title/shopId = %q/%q, want Product/shop-1", created.Title, created.ShopID)
	}
	if len(created.Items) != 2 || created.Items[0].ID == 0 || created.Items[1].ID == 0 || created.Items[0].ProductID != "product-enabled" || created.Items[0].Quantity != 2 || created.Items[0].TotalAmount != 200 || created.Items[1].TotalAmount != 250 {
		t.Fatalf("items = %#v, want two product snapshots", created.Items)
	}
	if created.Items[0].CreatedAt.IsZero() || created.Items[0].UpdatedAt.IsZero() || created.Items[1].CreatedAt.IsZero() || created.Items[1].UpdatedAt.IsZero() {
		t.Fatalf("item timestamps must be populated: %#v", created.Items)
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/v1/orders/"+created.ID, nil)
	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d; body = %s", getResponse.Code, http.StatusOK, getResponse.Body.String())
	}
	var fetched struct {
		CreatedAt time.Time `json:"createdAt"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if fetched.CreatedAt.IsZero() {
		t.Fatal("fetched order createdAt must be populated")
	}
}

func TestNewRouter_GetOrderNotFound(t *testing.T) {
	router, _ := testRouter()
	request := httptest.NewRequest(http.MethodGet, "/v1/orders/missing", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}

func TestNewRouter_UpdateOrder(t *testing.T) {
	router, _ := testRouter()
	createRequest := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(`{"userId":"user-before","items":[{"productId":"product-enabled","quantity":1}]}`))
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", createResponse.Code, http.StatusCreated)
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	updateRequest := httptest.NewRequest(http.MethodPut, "/v1/orders/"+created.ID, bytes.NewBufferString(`{"userId":"user-after","items":[{"productId":"product-enabled-2","quantity":3}]}`))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body = %s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}

	var updated struct {
		UserID      string    `json:"userId"`
		Title       string    `json:"title"`
		ShopID      string    `json:"shopId"`
		TotalAmount int64     `json:"totalAmount"`
		UpdatedAt   time.Time `json:"updatedAt"`
		Items       []struct {
			ID        int64     `json:"id"`
			ProductID string    `json:"productId"`
			Quantity  int64     `json:"quantity"`
			CreatedAt time.Time `json:"createdAt"`
			UpdatedAt time.Time `json:"updatedAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.UserID != "user-after" {
		t.Fatalf("userId = %q, want %q", updated.UserID, "user-after")
	}
	if updated.UpdatedAt.IsZero() {
		t.Fatal("updated order updatedAt must be populated")
	}
	if updated.Title != "Premium product" || updated.ShopID != "shop-2" || updated.TotalAmount != 750 || len(updated.Items) != 1 || updated.Items[0].ID == 0 || updated.Items[0].ProductID != "product-enabled-2" || updated.Items[0].Quantity != 3 {
		t.Fatalf("updated product snapshot = %#v, want product-enabled-2/Premium product/shop-2/750", updated)
	}
	if updated.Items[0].CreatedAt.IsZero() || updated.Items[0].UpdatedAt.IsZero() {
		t.Fatalf("updated item timestamps must be populated: %#v", updated.Items[0])
	}
}

func TestNewRouter_UpdateOrderRejectsMissingOrder(t *testing.T) {
	router, _ := testRouter()
	request := httptest.NewRequest(http.MethodPut, "/v1/orders/missing", bytes.NewBufferString(`{"userId":"user","items":[{"productId":"product-enabled","quantity":1}]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}

func TestNewRouter_UpdateOrderRejectsBlankUserID(t *testing.T) {
	router, _ := testRouter()
	request := httptest.NewRequest(http.MethodPut, "/v1/orders/missing", bytes.NewBufferString(`{"userId":"   ","items":[{"productId":"product-enabled","quantity":1}]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}

func TestNewRouter_ListOrders(t *testing.T) {
	router, repository := testRouter()
	for index := 0; index < 12; index++ {
		id := fmt.Sprintf("order-%02d", index)
		if err := repository.Save(context.Background(), orderdomain.Order{ID: id, UserID: "user", Title: "Product", ShopID: "shop-1", Status: orderdomain.StatusCreated, Items: []orderdomain.OrderItem{{ProductID: "product-enabled", Title: "Product", ShopID: "shop-1", UnitPrice: 100, Quantity: 1, TotalAmount: 100}}, TotalAmount: 100}); err != nil {
			t.Fatalf("seed order: %v", err)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/v1/orders", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}
	var page struct {
		Items []struct {
			ID        string    `json:"id"`
			CreatedAt time.Time `json:"createdAt"`
		} `json:"items"`
		Total      int64 `json:"total"`
		Page       int   `json:"page"`
		PageSize   int   `json:"pageSize"`
		TotalPages int   `json:"totalPages"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(page.Items) != 10 || page.Total != 12 || page.Page != 1 || page.PageSize != 10 || page.TotalPages != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if page.Items[0].ID != "order-11" {
		t.Fatalf("first item = %q, want newest order-11", page.Items[0].ID)
	}
	if page.Items[0].CreatedAt.IsZero() {
		t.Fatal("listed order createdAt must be populated")
	}

	secondRequest := httptest.NewRequest(http.MethodGet, "/v1/orders?page=2&pageSize=5", nil)
	secondResponse := httptest.NewRecorder()
	router.ServeHTTP(secondResponse, secondRequest)
	if secondResponse.Code != http.StatusOK {
		t.Fatalf("second-page status = %d, want %d; body = %s", secondResponse.Code, http.StatusOK, secondResponse.Body.String())
	}
}

func TestNewRouter_ListOrdersRejectsInvalidPagination(t *testing.T) {
	testCases := []struct {
		name string
		url  string
	}{
		{name: "page exceeds maximum", url: "/v1/orders?page=1001"},
		{name: "page size exceeds maximum", url: "/v1/orders?pageSize=51"},
		{name: "page is not an integer", url: "/v1/orders?page=first"},
		{name: "page size is zero", url: "/v1/orders?pageSize=0"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			router, _ := testRouter()
			request := httptest.NewRequest(http.MethodGet, testCase.url, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusBadRequest, response.Body.String())
			}
		})
	}
}

func testRouter() (*gin.Engine, *repo.MemoryOrderRepository) {
	gin.SetMode(gin.TestMode)
	repository := repo.NewMemoryOrderRepository()
	productRepository := repo.NewMemoryProductRepository()
	if err := productRepository.Save(context.Background(), productdomain.Product{ID: "product-enabled", ShopID: "shop-1", Name: "Product", Price: 100, Status: productdomain.StatusEnabled}); err != nil {
		panic(err)
	}
	if err := productRepository.Save(context.Background(), productdomain.Product{ID: "product-disabled", ShopID: "shop-1", Name: "Disabled product", Price: 100, Status: productdomain.StatusDisabled}); err != nil {
		panic(err)
	}
	if err := productRepository.Save(context.Background(), productdomain.Product{ID: "product-enabled-2", ShopID: "shop-2", Name: "Premium product", Price: 250, Status: productdomain.StatusEnabled}); err != nil {
		panic(err)
	}
	createService := orderapp.NewCreateService(repository, productRepository)
	getService := orderapp.NewGetService(repository)
	listService := orderapp.NewListService(repository)
	updateService := orderapp.NewUpdateService(repository, productRepository)
	productService := productapp.NewService(productRepository)
	return NewRouter(ordercontroller.New(createService, getService, listService, updateService), productcontroller.New(productService)), repository
}
