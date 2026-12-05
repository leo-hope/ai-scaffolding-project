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
	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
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

	gin.SetMode(gin.TestMode)
	repository := repo.NewGormOrderRepository(db)
	router := NewRouter(
		NewCreateOrderController(biz.NewCreateOrderService(repository)),
		NewGetOrderController(biz.NewGetOrderService(repository)),
	)

	createRequest := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(`{"userId":"mysql-user"}`))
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
	t.Cleanup(func() { db.Exec("DELETE FROM orders WHERE id = ?", created.ID) })

	getRequest := httptest.NewRequest(http.MethodGet, "/v1/orders/"+created.ID, nil)
	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", getResponse.Code, getResponse.Body.String())
	}
}
