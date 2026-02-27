package models

// PortfolioResponse represents the response from the portfolio endpoint.
type PortfolioResponse struct {
	Positions []Position `json:"positions"`
	Summary   Summary    `json:"summary"`
}

// Position represents a single position in the portfolio.
type Position struct {
	SecCode        string  `json:"secCode"`
	ClassCode      string  `json:"classCode"`
	Ticker         string  `json:"ticker"`
	ISIN           string  `json:"isin"`
	Quantity       int     `json:"quantity"`
	OpenPrice      float64 `json:"openPrice"`
	MarketPrice    float64 `json:"marketPrice"`
	MarketValue    float64 `json:"marketValue"`
	ProfitLoss     float64 `json:"profitLoss"`
	ProfitLossPct  float64 `json:"profitLossPct"`
	Currency       string  `json:"currency"`
}

// Summary represents the portfolio summary.
type Summary struct {
	TotalValue     float64 `json:"totalValue"`
	Cash           float64 `json:"cash"`
	ProfitLoss     float64 `json:"profitLoss"`
	ProfitLossPct  float64 `json:"profitLossPct"`
	Currency       string  `json:"currency"`
}

// PortfolioMessage represents a WebSocket message for portfolio updates.
type PortfolioMessage struct {
	Type string            `json:"type"`
	Data PortfolioResponse `json:"data"`
}
