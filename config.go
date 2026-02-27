package bcstrade

import (
	"net/http"
	"os"
	"time"
)

const (
	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second

	// DefaultRetryAttempts is the default number of retry attempts.
	DefaultRetryAttempts = 3

	// DefaultRetryDelay is the default delay between retries.
	DefaultRetryDelay = 500 * time.Millisecond
)

// Config holds all configuration for the BCS Trade API client.
type Config struct {
	// RefreshToken is the long-lived OAuth2 refresh token obtained from
	// the BCS Mir Investitsiy web interface. Required.
	// Can be set via BCS_TRADE_REFRESH_TOKEN environment variable.
	RefreshToken string

	// ClientID determines the access scope. Defaults to ClientIDRead.
	// Can be set via BCS_TRADE_CLIENT_ID environment variable.
	ClientID ClientID

	// HTTPClient allows providing a custom *http.Client (e.g., for testing
	// or custom transport configuration). If nil, a default client with
	// 30-second timeout is used.
	HTTPClient *http.Client

	// Timeout for HTTP requests. Defaults to 30 seconds.
	Timeout time.Duration

	// RetryAttempts is the number of retries for transient network errors.
	// Defaults to 3.
	RetryAttempts int

	// RetryDelay is the delay between retries. Defaults to 500ms.
	RetryDelay time.Duration

	// BaseURLs allows overriding the default API base URLs.
	// This is useful for testing with mock servers.
	BaseURLs BaseURLs

	// WSURLs allows overriding the default WebSocket URLs.
	// This is useful for testing with mock servers.
	WSURLs WSURLs
}

// BaseURLs holds the base URLs for each API service group.
type BaseURLs struct {
	Auth        string
	Limits      string
	Portfolio   string
	Information string
	MarketData  string
	Operations  string
}

// WSURLs holds the WebSocket URLs for each channel.
type WSURLs struct {
	Limits             string
	Portfolio          string
	MarginalIndicators string
	LastCandle         string
	OrderBook          string
	Quotes             string
	AllTrades          string
	OrderExecution     string
	TransactionStatus  string
}

// NewConfig creates a new Config with default values.
func NewConfig(refreshToken string) *Config {
	return &Config{
		RefreshToken:  refreshToken,
		ClientID:      ClientIDRead,
		Timeout:       30 * time.Second,
		RetryAttempts: 3,
		RetryDelay:    500 * time.Millisecond,
		BaseURLs:      DefaultBaseURLs(),
		WSURLs:        DefaultWSURLs(),
	}
}

// NewConfigFromEnv creates a new Config from environment variables.
// Required environment variables:
//   - BCS_TRADE_REFRESH_TOKEN: The OAuth2 refresh token
//
// Optional environment variables:
//   - BCS_TRADE_CLIENT_ID: The client ID scope (default: "trade-api-read")
func NewConfigFromEnv() (*Config, error) {
	refreshToken := os.Getenv("BCS_TRADE_REFRESH_TOKEN")
	if refreshToken == "" {
		return nil, &ValidationError{
			Field:   "BCS_TRADE_REFRESH_TOKEN",
			Message: "environment variable is required but not set",
		}
	}

	cfg := NewConfig(refreshToken)

	if clientID := os.Getenv("BCS_TRADE_CLIENT_ID"); clientID != "" {
		cfg.ClientID = ClientID(clientID)
	}

	return cfg, nil
}

// DefaultBaseURLs returns the default base URLs for all HTTP services.
func DefaultBaseURLs() BaseURLs {
	return BaseURLs{
		Auth:        DefaultAuthURL,
		Limits:      DefaultLimitsURL,
		Portfolio:   DefaultPortfolioURL,
		Information: DefaultInformationURL,
		MarketData:  DefaultMarketDataURL,
		Operations:  DefaultOperationsURL,
	}
}

// DefaultWSURLs returns the default WebSocket URLs for all channels.
func DefaultWSURLs() WSURLs {
	return WSURLs{
		Limits:             DefaultWSLimitsURL,
		Portfolio:          DefaultWSPortfolioURL,
		MarginalIndicators: DefaultWSMarginalIndicatorsURL,
		LastCandle:         DefaultWSLastCandleURL,
		OrderBook:          DefaultWSOrderBookURL,
		Quotes:             DefaultWSQuotesURL,
		AllTrades:          DefaultWSAllTradesURL,
		OrderExecution:     DefaultWSOrderExecutionURL,
		TransactionStatus:  DefaultWSTransactionStatusURL,
	}
}
