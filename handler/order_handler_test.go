package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"logitrack/response"
	"logitrack/service"

	"github.com/gin-gonic/gin"
)

func TestListOrdersRejectsExplicitInvalidPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewOrderHandler(service.NewOrderService(nil, nil, nil))

	tests := []string{
		"/api/v1/orders?page=0",
		"/api/v1/orders?page_size=0",
		"/api/v1/orders?page_size=101",
	}

	for _, target := range tests {
		t.Run(target, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodGet, target, nil)

			handler.ListOrders(context)

			assertInvalidPaginationResponse(t, recorder)
		})
	}
}

func TestListOrdersByWarehouseRejectsExplicitInvalidPagination(
	t *testing.T,
) {
	gin.SetMode(gin.TestMode)
	handler := NewOrderHandler(service.NewOrderService(nil, nil, nil))

	tests := []string{
		"/api/v1/warehouses/1/orders?page=0",
		"/api/v1/warehouses/1/orders?page_size=0",
		"/api/v1/warehouses/1/orders?page_size=101",
	}

	for _, target := range tests {
		t.Run(target, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodGet, target, nil)
			context.Params = gin.Params{{Key: "id", Value: "1"}}

			handler.ListOrdersByWarehouse(context)

			assertInvalidPaginationResponse(t, recorder)
		})
	}
}

func assertInvalidPaginationResponse(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) {
	t.Helper()

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("HTTP status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	var body response.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Code != 1001 {
		t.Fatalf("business code = %d, want 1001", body.Code)
	}
}
