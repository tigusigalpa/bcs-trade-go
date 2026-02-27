package models

import "time"

// GetCandlesParams holds the parameters for the historical candles endpoint.
type GetCandlesParams struct {
	ClassCode string
	Ticker    string
	StartDate time.Time
	EndDate   time.Time
	TimeFrame TimeFrame
}

// Bar represents a single OHLCV candlestick bar.
type Bar struct {
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume float64   `json:"volume"`
	Time   time.Time `json:"time"`
}

// CandlesResponse is the response from the historical candles endpoint.
type CandlesResponse struct {
	Ticker    string    `json:"ticker"`
	ClassCode string    `json:"classCode"`
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
	TimeFrame TimeFrame `json:"timeFrame"`
	Bars      []Bar     `json:"bars"`
}

// QuoteMessage represents a WebSocket message for quote updates.
type QuoteMessage struct {
	Type      string    `json:"type"`
	Ticker    string    `json:"ticker"`
	ClassCode string    `json:"classCode"`
	Bid       float64   `json:"bid"`
	Ask       float64   `json:"ask"`
	Last      float64   `json:"last"`
	Volume    float64   `json:"volume"`
	Time      time.Time `json:"time"`
}

// OrderBookMessage represents a WebSocket message for order book updates.
type OrderBookMessage struct {
	Type      string         `json:"type"`
	Ticker    string         `json:"ticker"`
	ClassCode string         `json:"classCode"`
	Bids      []OrderBookRow `json:"bids"`
	Asks      []OrderBookRow `json:"asks"`
	Time      time.Time      `json:"time"`
}

// OrderBookRow represents a single row in the order book.
type OrderBookRow struct {
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

// CandleMessage represents a WebSocket message for last candle updates.
type CandleMessage struct {
	Type      string    `json:"type"`
	Ticker    string    `json:"ticker"`
	ClassCode string    `json:"classCode"`
	TimeFrame TimeFrame `json:"timeFrame"`
	Bar       Bar       `json:"bar"`
}

// TradeMessage represents a WebSocket message for all trades (anonymous trades).
type TradeMessage struct {
	Type      string    `json:"type"`
	Ticker    string    `json:"ticker"`
	ClassCode string    `json:"classCode"`
	TradeID   string    `json:"tradeId"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	Side      string    `json:"side"`
	Time      time.Time `json:"time"`
}
