package controller

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
	infra "github.com/your-org/ai-scaffolding-project/internal/infra/mymoduleA"
)

func TestNewRouter_Health(t *testing.T) {
	router := testRouter()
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
	router := testRouter()
	request := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(`{"userId":"user-123"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusCreated, response.Body.String())
	}
}

func testRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	repository := infra.NewMemoryOrderRepository()
	service := biz.NewCreateOrderService(repository)
	return NewRouter(NewCreateOrderController(service))
}
