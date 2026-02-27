package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tigusigalpa/bcs-trade-go/models"
)

func TestOrdersService_Create(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/orders", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var req models.CreateOrderRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		assert.Equal(t, "SBER", req.Ticker)
		assert.Equal(t, "TQBR", req.ClassCode)
		assert.Equal(t, models.OrderSideBuy, req.Side)
		assert.Equal(t, models.OrderTypeLimit, req.OrderType)
		assert.Equal(t, 10, req.OrderQuantity)
		assert.NotNil(t, req.Price)
		assert.Equal(t, 250.50, *req.Price)

		resp := models.CreateOrderResponse{
			ClientOrderID: req.ClientOrderID,
			Status:        "accepted",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	service := NewOrdersService(http.DefaultClient, server.URL)

	price := 250.50
	req := &models.CreateOrderRequest{
		Side:          models.OrderSideBuy,
		OrderType:     models.OrderTypeLimit,
		OrderQuantity: 10,
		Ticker:        "SBER",
		ClassCode:     "TQBR",
		Price:         &price,
	}

	ctx := context.Background()
	resp, err := service.Create(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.NotEmpty(t, resp.ClientOrderID)
	assert.Equal(t, "accepted", resp.Status)
}

func TestOrdersService_Create_AutoUUID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req models.CreateOrderRequest
		json.NewDecoder(r.Body).Decode(&req)

		assert.NotEmpty(t, req.ClientOrderID)

		resp := models.CreateOrderResponse{
			ClientOrderID: req.ClientOrderID,
			Status:        "accepted",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	service := NewOrdersService(http.DefaultClient, server.URL)

	price := 250.50
	req := &models.CreateOrderRequest{
		Side:          models.OrderSideBuy,
		OrderType:     models.OrderTypeLimit,
		OrderQuantity: 10,
		Ticker:        "SBER",
		ClassCode:     "TQBR",
		Price:         &price,
	}

	ctx := context.Background()
	resp, err := service.Create(ctx, req)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.ClientOrderID)
}

func TestOrdersService_Create_ValidationError_MissingPrice(t *testing.T) {
	service := NewOrdersService(http.DefaultClient, "http://localhost")

	req := &models.CreateOrderRequest{
		Side:          models.OrderSideBuy,
		OrderType:     models.OrderTypeLimit,
		OrderQuantity: 10,
		Ticker:        "SBER",
		ClassCode:     "TQBR",
		Price:         nil,
	}

	ctx := context.Background()
	_, err := service.Create(ctx, req)
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "Price", validationErr.Field)
}

func TestOrdersService_Create_ValidationError_InvalidQuantity(t *testing.T) {
	service := NewOrdersService(http.DefaultClient, "http://localhost")

	req := &models.CreateOrderRequest{
		Side:          models.OrderSideBuy,
		OrderType:     models.OrderTypeMarket,
		OrderQuantity: 0,
		Ticker:        "SBER",
		ClassCode:     "TQBR",
	}

	ctx := context.Background()
	_, err := service.Create(ctx, req)
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "OrderQuantity", validationErr.Field)
}

func TestOrdersService_Cancel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Contains(t, r.URL.Path, "test-order-id")

		resp := models.CancelOrderResponse{
			ClientOrderID: "test-order-id",
			Status:        "cancelled",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	service := NewOrdersService(http.DefaultClient, server.URL)

	ctx := context.Background()
	resp, err := service.Cancel(ctx, "test-order-id")
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, "test-order-id", resp.ClientOrderID)
	assert.Equal(t, "cancelled", resp.Status)
}

func TestOrdersService_Status(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Contains(t, r.URL.Path, "test-order-id")

		resp := models.OrderStatus{
			ClientOrderID:  "test-order-id",
			Status:         "filled",
			Side:           models.OrderSideBuy,
			OrderType:      models.OrderTypeLimit,
			Ticker:         "SBER",
			ClassCode:      "TQBR",
			OrderQuantity:  10,
			FilledQuantity: 10,
			Price:          250.50,
			AveragePrice:   250.45,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	service := NewOrdersService(http.DefaultClient, server.URL)

	ctx := context.Background()
	status, err := service.Status(ctx, "test-order-id")
	require.NoError(t, err)
	require.NotNil(t, status)

	assert.Equal(t, "test-order-id", status.ClientOrderID)
	assert.Equal(t, "filled", status.Status)
	assert.Equal(t, 10, status.FilledQuantity)
}
