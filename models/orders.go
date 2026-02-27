package models

import "time"

// CreateOrderRequest is the request body for creating a new trading order.
// Docs: https://trade-api.bcs.ru/http/operations/create
type CreateOrderRequest struct {
	// ClientOrderID is a client-generated UUID v4 to identify the order.
	// If empty, the client will auto-generate one.
	ClientOrderID string    `json:"clientOrderId"`
	Side          OrderSide `json:"side"`
	OrderType     OrderType `json:"orderType"`
	OrderQuantity int       `json:"orderQuantity"`
	Ticker        string    `json:"ticker"`
	ClassCode     string    `json:"classCode"`
	// Price is required when OrderType is OrderTypeLimit.
	Price *float64 `json:"price,omitempty"`
}

// CreateOrderResponse is the response from the create order endpoint.
type CreateOrderResponse struct {
	ClientOrderID string `json:"clientOrderId"`
	Status        string `json:"status"`
}

// EditOrderRequest is the request body for editing an existing order.
type EditOrderRequest struct {
	OrderQuantity *int     `json:"orderQuantity,omitempty"`
	Price         *float64 `json:"price,omitempty"`
}

// EditOrderResponse is the response from the edit order endpoint.
type EditOrderResponse struct {
	ClientOrderID string `json:"clientOrderId"`
	Status        string `json:"status"`
}

// CancelOrderResponse is the response from the cancel order endpoint.
type CancelOrderResponse struct {
	ClientOrderID string `json:"clientOrderId"`
	Status        string `json:"status"`
}

// OrderStatus represents the status of an order.
type OrderStatus struct {
	ClientOrderID  string    `json:"clientOrderId"`
	ExchangeID     string    `json:"exchangeId"`
	Status         string    `json:"status"`
	Side           OrderSide `json:"side"`
	OrderType      OrderType `json:"orderType"`
	Ticker         string    `json:"ticker"`
	ClassCode      string    `json:"classCode"`
	OrderQuantity  int       `json:"orderQuantity"`
	FilledQuantity int       `json:"filledQuantity"`
	Price          float64   `json:"price"`
	AveragePrice   float64   `json:"averagePrice"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// OrdersListResponse represents the response from the all orders endpoint.
type OrdersListResponse struct {
	Orders []OrderStatus `json:"orders"`
}

// OrderExecutionMessage represents a WebSocket message for order execution status updates.
type OrderExecutionMessage struct {
	Type          string    `json:"type"`
	ClientOrderID string    `json:"clientOrderId"`
	ExchangeID    string    `json:"exchangeId"`
	Status        string    `json:"status"`
	FilledQty     int       `json:"filledQty"`
	AveragePrice  float64   `json:"averagePrice"`
	Time          time.Time `json:"time"`
}

// TransactionStatusMessage represents a WebSocket message for transaction status updates.
type TransactionStatusMessage struct {
	Type          string    `json:"type"`
	TransactionID string    `json:"transactionId"`
	Status        string    `json:"status"`
	Message       string    `json:"message"`
	Time          time.Time `json:"time"`
}
