// Package bcstrade provides a production-ready Go client for the BCS Trade API.
//
// BCS Trade API is the trading API provided by BCS Broker (Russia) for programmatic
// access to trading operations, market data, portfolio information, and more.
//
// Official API documentation: https://trade-api.bcs.ru
//
// Basic usage:
//
//	ctx := context.Background()
//	client, err := bcstrade.NewFromEnv(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	portfolio, err := client.Portfolio.Get(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
package bcstrade

// ClientID represents the OAuth2 client_id scope for the API.
type ClientID string

const (
	// ClientIDRead grants read-only access to the API.
	// Use this for market data, portfolio viewing, and information queries.
	ClientIDRead ClientID = "trade-api-read"

	// ClientIDWrite grants full trading access to the API.
	// Use this for creating, editing, and canceling orders.
	ClientIDWrite ClientID = "trade-api-write"
)

const (
	// DefaultAuthURL is the default OAuth2 token endpoint.
	DefaultAuthURL = "https://be.broker.ru/trade-api-keycloak/realms/tradeapi/protocol/openid-connect/token"

	// DefaultLimitsURL is the default base URL for the Limits service.
	DefaultLimitsURL = "https://be.broker.ru/trade-api-bff-limit/api/v1"

	// DefaultPortfolioURL is the default base URL for the Portfolio service.
	DefaultPortfolioURL = "https://be.broker.ru/trade-api-bff-portfolio/api/v1"

	// DefaultInformationURL is the default base URL for the Information service.
	DefaultInformationURL = "https://be.broker.ru/trade-api-information-service/api/v1"

	// DefaultMarketDataURL is the default base URL for the Market Data service.
	DefaultMarketDataURL = "https://be.broker.ru/trade-api-market-data-connector/api/v1"

	// DefaultOperationsURL is the default base URL for the Operations service (Orders and Deals).
	DefaultOperationsURL = "https://be.broker.ru/trade-api-bff-operations/api/v1"

	// DefaultWSLimitsURL is the default WebSocket URL for Limits.
	DefaultWSLimitsURL = "wss://ws.broker.ru/trade-api-bff-limit/api/v1/limits/ws"

	// DefaultWSPortfolioURL is the default WebSocket URL for Portfolio.
	DefaultWSPortfolioURL = "wss://ws.broker.ru/trade-api-bff-portfolio/api/v1/portfolio/ws"

	// DefaultWSMarginalIndicatorsURL is the default WebSocket URL for Marginal Indicators.
	DefaultWSMarginalIndicatorsURL = "wss://ws.broker.ru/trade-api-bff-marginal-indicators/api/v1/marginal-indicators/ws"

	// DefaultWSLastCandleURL is the default WebSocket URL for Last Candle.
	DefaultWSLastCandleURL = "wss://ws.broker.ru/trade-api-market-data-connector/api/v1/last-candle/ws"

	// DefaultWSOrderBookURL is the default WebSocket URL for Order Book.
	DefaultWSOrderBookURL = "wss://ws.broker.ru/trade-api-market-data-connector/api/v1/order-book/ws"

	// DefaultWSQuotesURL is the default WebSocket URL for Quotes.
	DefaultWSQuotesURL = "wss://ws.broker.ru/trade-api-market-data-connector/api/v1/quotes/ws"

	// DefaultWSAllTradesURL is the default WebSocket URL for All Trades.
	DefaultWSAllTradesURL = "wss://ws.broker.ru/trade-api-market-data-connector/api/v1/all-trades/ws"

	// DefaultWSOrderExecutionURL is the default WebSocket URL for Order Execution Status.
	DefaultWSOrderExecutionURL = "wss://ws.broker.ru/trade-api-bff-operations/api/v1/orders/execution-status/ws"

	// DefaultWSTransactionStatusURL is the default WebSocket URL for Transaction Status.
	DefaultWSTransactionStatusURL = "wss://ws.broker.ru/trade-api-bff-operations/api/v1/orders/transaction-status/ws"
)
