//go:build integration

package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/your-org/ai-scaffolding-project/config"
	ordercontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/order"
	productcontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/product"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal/repo"
)

func TestOrderHTTPMySQLIntegration(t *testing.T) {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		t.Skip("MYSQL_DSN is required for integration tests")
	}

	db, closeDB, err := dal.OpenMySQL(context.Background(), config.DatabaseConfig{MySQLDSN: dsn, AutoMigrate: true})
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = closeDB() })
	if err := repo.AutoMigrateOrder(db); err != nil {
		t.Fatalf("migrate orders: %v", err)
	}
	if err := repo.AutoMigrateProduct(db); err != nil {
		t.Fatalf("migrate products: %v", err)
	}

	gin.SetMode(gin.TestMode)
	repository := repo.NewGormOrderRepository(db)
	productRepository := repo.NewGormProductRepository(db)
	productService := productapp.NewService(productRepository)
	router := NewRouter(
		ordercontroller.New(
			orderapp.NewCreateService(repository, productRepository),
			orderapp.NewGetService(repository),
			orderapp.NewListService(repository),
			orderapp.NewUpdateService(repository, productRepository),
		),
		productcontroller.New(productService),
	)

	productRequest := httptest.NewRequest(http.MethodPost, "/v1/products", bytes.NewBufferString(`{"shopId":"mysql-shop","name":"MySQL product","price":100}`))
	productRequest.Header.Set("Content-Type", "application/json")
	productResponse := httptest.NewRecorder()
	router.ServeHTTP(productResponse, productRequest)
	if productResponse.Code != http.StatusCreated {
		t.Fatalf("product create status = %d, body = %s", productResponse.Code, productResponse.Body.String())
	}
	var product struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(productResponse.Body.Bytes(), &product); err != nil {
		t.Fatalf("decode product response: %v", err)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM products WHERE id = ?", product.ID) })

	createdIDs := make([]string, 0, 12)
	for index := 0; index < 12; index++ {
		createRequest := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(`{"userId":"mysql-user","items":[{"productId":"`+product.ID+`","quantity":1}]}`))
		createRequest.Header.Set("Content-Type", "application/json")
		createResponse := httptest.NewRecorder()
		router.ServeHTTP(createResponse, createRequest)
		if createResponse.Code != http.StatusCreated {
			t.Fatalf("create status = %d, body = %s", createResponse.Code, createResponse.Body.String())
		}

		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
			t.Fatalf("decode create response: %v", err)
		}
		createdIDs = append(createdIDs, created.ID)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM order_items WHERE order_id IN ?", createdIDs)
		db.Exec("DELETE FROM orders WHERE id IN ?", createdIDs)
	})

	getRequest := httptest.NewRequest(http.MethodGet, "/v1/orders/"+createdIDs[0], nil)
	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", getResponse.Code, getResponse.Body.String())
	}

	updateRequest := httptest.NewRequest(http.MethodPut, "/v1/orders/"+createdIDs[0], bytes.NewBufferString(`{"userId":"mysql-user-updated","items":[{"productId":"`+product.ID+`","quantity":2}]}`))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", updateResponse.Code, updateResponse.Body.String())
	}
	verifyRequest := httptest.NewRequest(http.MethodGet, "/v1/orders/"+createdIDs[0], nil)
	verifyResponse := httptest.NewRecorder()
	router.ServeHTTP(verifyResponse, verifyRequest)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("verify status = %d, body = %s", verifyResponse.Code, verifyResponse.Body.String())
	}
	var verified struct {
		UserID string `json:"userId"`
	}
	if err := json.Unmarshal(verifyResponse.Body.Bytes(), &verified); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	if verified.UserID != "mysql-user-updated" {
		t.Fatalf("updated userId = %q, want %q", verified.UserID, "mysql-user-updated")
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/v1/orders?page=2&pageSize=5", nil)
	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listResponse.Code, listResponse.Body.String())
	}
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Total      int64 `json:"total"`
		Page       int   `json:"page"`
		PageSize   int   `json:"pageSize"`
		TotalPages int   `json:"totalPages"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(page.Items) != 5 || page.Total < 12 || page.Page != 2 || page.PageSize != 5 || page.TotalPages < 3 {
		t.Fatalf("unexpected page: %#v", page)
	}
}
