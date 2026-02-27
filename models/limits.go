package models

// LimitsResponse represents the response from the limits endpoint.
type LimitsResponse struct {
	DepoLimit      []DepoLimit      `json:"depoLimit"`
	FutureHolding  []FutureHolding  `json:"futureHolding"`
	MoneyLimits    []MoneyLimit     `json:"moneyLimits"`
	FuturesLimits  []FuturesLimit   `json:"futuresLimits"`
}

// DepoLimit represents a deposit limit.
type DepoLimit struct {
	SecCode       string  `json:"secCode"`
	ClassCode     string  `json:"classCode"`
	OpenBalance   float64 `json:"openBalance"`
	CurrentBalance float64 `json:"currentBalance"`
	Blocked       float64 `json:"blocked"`
	Free          float64 `json:"free"`
}

// FutureHolding represents a futures position.
type FutureHolding struct {
	SecCode        string  `json:"secCode"`
	ClassCode      string  `json:"classCode"`
	TotalNet       int     `json:"totalNet"`
	OpenBalance    int     `json:"openBalance"`
	CurrentBalance int     `json:"currentBalance"`
	Blocked        int     `json:"blocked"`
	Free           int     `json:"free"`
}

// MoneyLimit represents a money limit for a specific currency.
type MoneyLimit struct {
	Currency       string  `json:"currency"`
	OpenBalance    float64 `json:"openBalance"`
	CurrentBalance float64 `json:"currentBalance"`
	Blocked        float64 `json:"blocked"`
	Free           float64 `json:"free"`
}

// FuturesLimit represents futures trading limits.
type FuturesLimit struct {
	Currency       string  `json:"currency"`
	OpenBalance    float64 `json:"openBalance"`
	CurrentBalance float64 `json:"currentBalance"`
	Blocked        float64 `json:"blocked"`
	Free           float64 `json:"free"`
	VarMargin      float64 `json:"varMargin"`
}

// LimitsMessage represents a WebSocket message for limits updates.
type LimitsMessage struct {
	Type string         `json:"type"`
	Data LimitsResponse `json:"data"`
}
