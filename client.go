package bcstrade

import (
	"context"
	"net/http"

	"github.com/tigusigalpa/bcs-trade-go/services"
	"github.com/tigusigalpa/bcs-trade-go/websocket"
)

// Client is the main BCS Trade API client.
type Client struct {
	Information *services.InformationService
	Limits      *services.LimitsService
	Portfolio   *services.PortfolioService
	MarketData  *services.MarketDataService
	Orders      *services.OrdersService
	Deals       *services.DealsService
	WebSocket   *websocket.WSClient
}

// New creates and returns a new BCS Trade API Client.
// It initializes the token source and all service groups.
// The provided context is used for the initial token fetch.
func New(ctx context.Context, cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, &ValidationError{
			Field:   "Config",
			Message: "config cannot be nil",
		}
	}

	if cfg.RefreshToken == "" {
		return nil, &ValidationError{
			Field:   "RefreshToken",
			Message: "refresh token is required",
		}
	}

	if cfg.ClientID == "" {
		cfg.ClientID = ClientIDRead
	}

	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}

	if cfg.RetryAttempts == 0 {
		cfg.RetryAttempts = DefaultRetryAttempts
	}

	if cfg.RetryDelay == 0 {
		cfg.RetryDelay = DefaultRetryDelay
	}

	if cfg.BaseURLs.Auth == "" {
		cfg.BaseURLs = DefaultBaseURLs()
	}

	if cfg.WSURLs.Quotes == "" {
		cfg.WSURLs = DefaultWSURLs()
	}

	tokenSource, err := newTokenSource(ctx, cfg)
	if err != nil {
		return nil, err
	}

	baseTransport := cfg.HTTPClient
	if baseTransport == nil {
		baseTransport = &http.Client{
			Timeout: cfg.Timeout,
		}
	}

	transport := newTransport(baseTransport.Transport, tokenSource)
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
	}

	wsURLs := websocket.WSURLs{
		Limits:             cfg.WSURLs.Limits,
		Portfolio:          cfg.WSURLs.Portfolio,
		MarginalIndicators: cfg.WSURLs.MarginalIndicators,
		LastCandle:         cfg.WSURLs.LastCandle,
		OrderBook:          cfg.WSURLs.OrderBook,
		Quotes:             cfg.WSURLs.Quotes,
		AllTrades:          cfg.WSURLs.AllTrades,
		OrderExecution:     cfg.WSURLs.OrderExecution,
		TransactionStatus:  cfg.WSURLs.TransactionStatus,
	}

	return &Client{
		Information: services.NewInformationService(httpClient, cfg.BaseURLs.Information),
		Limits:      services.NewLimitsService(httpClient, cfg.BaseURLs.Limits),
		Portfolio:   services.NewPortfolioService(httpClient, cfg.BaseURLs.Portfolio),
		MarketData:  services.NewMarketDataService(httpClient, cfg.BaseURLs.MarketData),
		Orders:      services.NewOrdersService(httpClient, cfg.BaseURLs.Operations),
		Deals:       services.NewDealsService(httpClient, cfg.BaseURLs.Operations),
		WebSocket:   websocket.NewWSClient(tokenSource, wsURLs),
	}, nil
}

// NewFromEnv creates a new Client using configuration from environment variables:
//
//	BCS_TRADE_REFRESH_TOKEN (required)
//	BCS_TRADE_CLIENT_ID     (optional, defaults to "trade-api-read")
func NewFromEnv(ctx context.Context) (*Client, error) {
	cfg, err := NewConfigFromEnv()
	if err != nil {
		return nil, err
	}

	return New(ctx, cfg)
}
