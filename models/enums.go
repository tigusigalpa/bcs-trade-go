package models

// OrderSide represents the direction of a trading order.
type OrderSide string

const (
	// OrderSideBuy represents a buy order.
	OrderSideBuy OrderSide = "1"
	// OrderSideSell represents a sell order.
	OrderSideSell OrderSide = "2"
)

// OrderType represents the type of a trading order.
type OrderType string

const (
	// OrderTypeMarket represents a market order (executed at current market price).
	OrderTypeMarket OrderType = "1"
	// OrderTypeLimit represents a limit order (executed at specified price or better).
	OrderTypeLimit OrderType = "2"
)

// TimeFrame represents the candle interval for market data.
type TimeFrame string

const (
	// TimeFrameM1 represents 1-minute candles.
	TimeFrameM1 TimeFrame = "M1"
	// TimeFrameM5 represents 5-minute candles.
	TimeFrameM5 TimeFrame = "M5"
	// TimeFrameM15 represents 15-minute candles.
	TimeFrameM15 TimeFrame = "M15"
	// TimeFrameM30 represents 30-minute candles.
	TimeFrameM30 TimeFrame = "M30"
	// TimeFrameH1 represents 1-hour candles.
	TimeFrameH1 TimeFrame = "H1"
	// TimeFrameH4 represents 4-hour candles.
	TimeFrameH4 TimeFrame = "H4"
	// TimeFrameD represents daily candles.
	TimeFrameD TimeFrame = "D"
	// TimeFrameW represents weekly candles.
	TimeFrameW TimeFrame = "W"
	// TimeFrameMN represents monthly candles.
	TimeFrameMN TimeFrame = "MN"
)

// InstrumentType represents the type of financial instrument.
type InstrumentType string

const (
	// InstrumentTypeStock represents a stock/equity.
	InstrumentTypeStock InstrumentType = "STOCK"
	// InstrumentTypeBond represents a bond.
	InstrumentTypeBond InstrumentType = "BOND"
	// InstrumentTypeFuture represents a futures contract.
	InstrumentTypeFuture InstrumentType = "FUTURE"
	// InstrumentTypeOption represents an options contract.
	InstrumentTypeOption InstrumentType = "OPTION"
	// InstrumentTypeCurrency represents a currency pair.
	InstrumentTypeCurrency InstrumentType = "CURRENCY"
)
