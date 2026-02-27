package models

import "time"

// DailySchedule represents the trading schedule for a specific day.
type DailySchedule struct {
	Date       string          `json:"date"`
	ClassCode  string          `json:"classCode"`
	Ticker     string          `json:"ticker"`
	Sessions   []TradingSession `json:"sessions"`
}

// TradingSession represents a single trading session within a day.
type TradingSession struct {
	SessionType string    `json:"sessionType"`
	StartTime   time.Time `json:"startTime"`
	EndTime     time.Time `json:"endTime"`
}

// Instrument represents a financial instrument.
type Instrument struct {
	Ticker       string         `json:"ticker"`
	ClassCode    string         `json:"classCode"`
	ISIN         string         `json:"isin"`
	Name         string         `json:"name"`
	ShortName    string         `json:"shortName"`
	Type         InstrumentType `json:"type"`
	Currency     string         `json:"currency"`
	LotSize      int            `json:"lotSize"`
	MinStep      float64        `json:"minStep"`
	StepPrice    float64        `json:"stepPrice"`
}

// InstrumentsByISINResponse represents the response from the instruments by ISIN endpoint.
type InstrumentsByISINResponse struct {
	Instruments []Instrument `json:"instruments"`
}

// InstrumentByTickerResponse represents the response from the instrument by ticker endpoint.
type InstrumentByTickerResponse struct {
	Instrument Instrument `json:"instrument"`
}

// InstrumentsByTypeResponse represents the response from the instruments by type endpoint.
type InstrumentsByTypeResponse struct {
	Instruments []Instrument `json:"instruments"`
}

// TradingStatus represents the trading status of an instrument.
type TradingStatus struct {
	Ticker    string `json:"ticker"`
	ClassCode string `json:"classCode"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

// TradingStatusesResponse represents the response from the trading statuses endpoint.
type TradingStatusesResponse struct {
	Statuses []TradingStatus `json:"statuses"`
}
