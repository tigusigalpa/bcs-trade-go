package models

import "time"

// Deal represents an executed trade/deal.
type Deal struct {
	DealID        string    `json:"dealId"`
	ClientOrderID string    `json:"clientOrderId"`
	ExchangeID    string    `json:"exchangeId"`
	Ticker        string    `json:"ticker"`
	ClassCode     string    `json:"classCode"`
	Side          OrderSide `json:"side"`
	Quantity      int       `json:"quantity"`
	Price         float64   `json:"price"`
	Volume        float64   `json:"volume"`
	Commission    float64   `json:"commission"`
	Currency      string    `json:"currency"`
	ExecutedAt    time.Time `json:"executedAt"`
}

// DealsListResponse represents the response from the all deals endpoint.
type DealsListResponse struct {
	Deals []Deal `json:"deals"`
}
