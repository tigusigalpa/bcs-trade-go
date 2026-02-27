package models

// MarginalIndicators represents marginal trading indicators.
type MarginalIndicators struct {
	Equity           float64 `json:"equity"`
	InitialMargin    float64 `json:"initialMargin"`
	MaintenanceMargin float64 `json:"maintenanceMargin"`
	MarginLevel      float64 `json:"marginLevel"`
	FreeMargin       float64 `json:"freeMargin"`
	Currency         string  `json:"currency"`
}

// MarginalIndicatorsMessage represents a WebSocket message for marginal indicators updates.
type MarginalIndicatorsMessage struct {
	Type string             `json:"type"`
	Data MarginalIndicators `json:"data"`
}
