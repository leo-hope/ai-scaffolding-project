package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewRouter_ProductCRUD(t *testing.T) {
	router, _ := testRouter()
	createRequest := httptest.NewRequest(http.MethodPost, "/v1/products", bytes.NewBufferString(`{"shopId":"shop-1","name":"Starter","price":9900}`))
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body = %s", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}

	var created struct {
		ID        string    `json:"id"`
		ShopID    string    `json:"shopId"`
		Status    string    `json:"status"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Status != "enabled" {
		t.Fatalf("status = %q, want enabled", created.Status)
	}
	if created.ShopID != "shop-1" {
		t.Fatalf("shopId = %q, want shop-1", created.ShopID)
	}
	if created.UpdatedAt.IsZero() {
		t.Fatal("created product updatedAt must be populated")
	}

	updateRequest := httptest.NewRequest(http.MethodPut, "/v1/products/"+created.ID, bytes.NewBufferString(`{"name":"Pro","price":19900,"status":"enabled"}`))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body = %s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/v1/products/"+created.ID, nil)
	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", getResponse.Code, http.StatusOK)
	}
	var product struct {
		Name      string    `json:"name"`
		Price     int64     `json:"price"`
		Status    string    `json:"status"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &product); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if product.Name != "Pro" || product.Price != 19900 || product.Status != "enabled" {
		t.Fatalf("unexpected product: %#v", product)
	}
	if product.UpdatedAt.IsZero() {
		t.Fatal("updated product updatedAt must be populated")
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/v1/products/"+created.ID, nil)
	deleteResponse := httptest.NewRecorder()
	router.ServeHTTP(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}

	disabledRequest := httptest.NewRequest(http.MethodGet, "/v1/products/"+created.ID, nil)
	disabledResponse := httptest.NewRecorder()
	router.ServeHTTP(disabledResponse, disabledRequest)
	if disabledResponse.Code != http.StatusOK {
		t.Fatalf("disabled get status = %d, want %d", disabledResponse.Code, http.StatusOK)
	}
	if err := json.Unmarshal(disabledResponse.Body.Bytes(), &product); err != nil {
		t.Fatalf("decode disabled product: %v", err)
	}
	if product.Status != "disabled" {
		t.Fatalf("disabled status = %q, want disabled", product.Status)
	}
}

func TestNewRouter_ProductListAndValidation(t *testing.T) {
	router, _ := testRouter()
	for index := 0; index < 12; index++ {
		request := httptest.NewRequest(http.MethodPost, "/v1/products", bytes.NewBufferString(`{"shopId":"shop-1","name":"Product","price":100}`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("create status = %d, want %d", response.Code, http.StatusCreated)
		}
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/v1/products", nil)
	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	var page struct {
		Items      []json.RawMessage `json:"items"`
		Total      int64             `json:"total"`
		Page       int               `json:"page"`
		PageSize   int               `json:"pageSize"`
		TotalPages int               `json:"totalPages"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(page.Items) != 10 || page.Total != 15 || page.Page != 1 || page.PageSize != 10 || page.TotalPages != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}

	invalidRequest := httptest.NewRequest(http.MethodPost, "/v1/products", bytes.NewBufferString(`{"shopId":"shop-1","name":"","price":-1}`))
	invalidRequest.Header.Set("Content-Type", "application/json")
	invalidResponse := httptest.NewRecorder()
	router.ServeHTTP(invalidResponse, invalidRequest)
	if invalidResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status = %d, want %d", invalidResponse.Code, http.StatusUnprocessableEntity)
	}

	missingShopRequest := httptest.NewRequest(http.MethodPost, "/v1/products", bytes.NewBufferString(`{"name":"Product","price":100}`))
	missingShopRequest.Header.Set("Content-Type", "application/json")
	missingShopResponse := httptest.NewRecorder()
	router.ServeHTTP(missingShopResponse, missingShopRequest)
	if missingShopResponse.Code != http.StatusBadRequest {
		t.Fatalf("missing shopId status = %d, want %d", missingShopResponse.Code, http.StatusBadRequest)
	}
}

func TestNewRouter_OrderRejectsDisabledProduct(t *testing.T) {
	router, _ := testRouter()
	request := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(`{"userId":"user","items":[{"productId":"product-disabled","quantity":1}]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
}
