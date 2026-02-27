package models

// InstrumentDiscount represents a discount for a specific instrument.
type InstrumentDiscount struct {
	Ticker    string  `json:"ticker"`
	ClassCode string  `json:"classCode"`
	ISIN      string  `json:"isin"`
	Discount  float64 `json:"discount"`
	RateDown  float64 `json:"rateDown"`
	RateUp    float64 `json:"rateUp"`
}

// InstrumentsDiscountsResponse represents the response from the instruments discounts endpoint.
type InstrumentsDiscountsResponse struct {
	Discounts []InstrumentDiscount `json:"discounts"`
}
