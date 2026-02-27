package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/tigusigalpa/bcs-trade-go/models"
)

// OrdersService provides access to the Orders API.
type OrdersService struct {
	client  *http.Client
	baseURL string
}

// NewOrdersService creates a new OrdersService.
func NewOrdersService(client *http.Client, baseURL string) *OrdersService {
	return &OrdersService{
		client:  client,
		baseURL: baseURL,
	}
}

// Create creates a new trading order.
// If ClientOrderID is empty, a UUID v4 will be auto-generated.
// Docs: https://trade-api.bcs.ru/http/operations/create
func (s *OrdersService) Create(ctx context.Context, req *models.CreateOrderRequest) (*models.CreateOrderResponse, error) {
	if err := validateCreateOrderRequest(req); err != nil {
		return nil, err
	}

	if req.ClientOrderID == "" {
		req.ClientOrderID = uuid.New().String()
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", s.baseURL+"/orders", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result models.CreateOrderResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// Cancel cancels an existing order.
// Docs: https://trade-api.bcs.ru/http/operations/cancel
func (s *OrdersService) Cancel(ctx context.Context, clientOrderID string) (*models.CancelOrderResponse, error) {
	if clientOrderID == "" {
		return nil, &ValidationError{
			Field:   "ClientOrderID",
			Message: "clientOrderId is required",
		}
	}

	url := fmt.Sprintf("%s/orders/%s", s.baseURL, clientOrderID)
	httpReq, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result models.CancelOrderResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// Edit edits an existing order.
// Docs: https://trade-api.bcs.ru/http/operations/edit
func (s *OrdersService) Edit(ctx context.Context, clientOrderID string, req *models.EditOrderRequest) (*models.EditOrderResponse, error) {
	if clientOrderID == "" {
		return nil, &ValidationError{
			Field:   "ClientOrderID",
			Message: "clientOrderId is required",
		}
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/orders/%s", s.baseURL, clientOrderID)
	httpReq, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result models.EditOrderResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// All retrieves all orders.
// Docs: https://trade-api.bcs.ru/http/operations/all-order-list
func (s *OrdersService) All(ctx context.Context) ([]models.OrderStatus, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", s.baseURL+"/orders", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result models.OrdersListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Orders, nil
}

// Status retrieves the status of a specific order.
// Docs: https://trade-api.bcs.ru/http/operations/get-order-status
func (s *OrdersService) Status(ctx context.Context, clientOrderID string) (*models.OrderStatus, error) {
	if clientOrderID == "" {
		return nil, &ValidationError{
			Field:   "ClientOrderID",
			Message: "clientOrderId is required",
		}
	}

	url := fmt.Sprintf("%s/orders/%s", s.baseURL, clientOrderID)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result models.OrderStatus
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// validateCreateOrderRequest validates the create order request.
func validateCreateOrderRequest(req *models.CreateOrderRequest) error {
	if req.Ticker == "" {
		return &ValidationError{
			Field:   "Ticker",
			Message: "ticker is required",
		}
	}
	if req.ClassCode == "" {
		return &ValidationError{
			Field:   "ClassCode",
			Message: "classCode is required",
		}
	}
	if req.OrderQuantity < 1 {
		return &ValidationError{
			Field:   "OrderQuantity",
			Message: "orderQuantity must be >= 1",
		}
	}
	if req.OrderType == models.OrderTypeLimit && (req.Price == nil || *req.Price < 1e-7) {
		return &ValidationError{
			Field:   "Price",
			Message: "price is required for limit orders and must be >= 1e-7",
		}
	}
	if req.Side != models.OrderSideBuy && req.Side != models.OrderSideSell {
		return &ValidationError{
			Field:   "Side",
			Message: "side must be '1' (buy) or '2' (sell)",
		}
	}
	if req.OrderType != models.OrderTypeMarket && req.OrderType != models.OrderTypeLimit {
		return &ValidationError{
			Field:   "OrderType",
			Message: "orderType must be '1' (market) or '2' (limit)",
		}
	}

	return nil
}
