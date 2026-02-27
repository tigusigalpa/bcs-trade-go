package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/oauth2"
)

// WSClient is the WebSocket client for BCS Trade API.
type WSClient struct {
	tokenSource oauth2.TokenSource
	urls        WSURLs
	dialer      *websocket.Dialer
}

// WSURLs holds all WebSocket URLs.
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

// NewWSClient creates a new WebSocket client.
func NewWSClient(tokenSource oauth2.TokenSource, urls WSURLs) *WSClient {
	return &WSClient{
		tokenSource: tokenSource,
		urls:        urls,
		dialer: &websocket.Dialer{
			HandshakeTimeout: 30 * time.Second,
		},
	}
}

// wsConnection represents a single WebSocket connection with reconnection logic.
type wsConnection struct {
	client      *WSClient
	url         string
	ctx         context.Context
	cancel      context.CancelFunc
	conn        *websocket.Conn
	mu          sync.Mutex
	reconnectCh chan struct{}
	dataCh      chan []byte
	errCh       chan error
}

// dial establishes a WebSocket connection with authentication.
func (c *WSClient) dial(ctx context.Context, url string) (*websocket.Conn, error) {
	token, err := c.tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+token.AccessToken)

	conn, _, err := c.dialer.DialContext(ctx, url, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to dial WebSocket: %w", err)
	}

	return conn, nil
}

// newConnection creates a new WebSocket connection with reconnection logic.
func (c *WSClient) newConnection(ctx context.Context, url string) (*wsConnection, error) {
	connCtx, cancel := context.WithCancel(ctx)

	wsc := &wsConnection{
		client:      c,
		url:         url,
		ctx:         connCtx,
		cancel:      cancel,
		reconnectCh: make(chan struct{}, 1),
		dataCh:      make(chan []byte, 100),
		errCh:       make(chan error, 10),
	}

	conn, err := c.dial(connCtx, url)
	if err != nil {
		cancel()
		return nil, err
	}

	wsc.conn = conn

	go wsc.readLoop()
	go wsc.reconnectLoop()

	return wsc, nil
}

// readLoop reads messages from the WebSocket connection.
func (wsc *wsConnection) readLoop() {
	for {
		select {
		case <-wsc.ctx.Done():
			return
		default:
		}

		wsc.mu.Lock()
		conn := wsc.conn
		wsc.mu.Unlock()

		if conn == nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		_, message, err := conn.ReadMessage()
		if err != nil {
			wsc.errCh <- fmt.Errorf("read error: %w", err)
			wsc.triggerReconnect()
			continue
		}

		select {
		case wsc.dataCh <- message:
		case <-wsc.ctx.Done():
			return
		}
	}
}

// reconnectLoop handles reconnection with exponential backoff.
func (wsc *wsConnection) reconnectLoop() {
	backoff := time.Second
	maxBackoff := 60 * time.Second

	for {
		select {
		case <-wsc.ctx.Done():
			wsc.close()
			return
		case <-wsc.reconnectCh:
			wsc.close()

			time.Sleep(backoff)

			conn, err := wsc.client.dial(wsc.ctx, wsc.url)
			if err != nil {
				wsc.errCh <- fmt.Errorf("reconnect failed: %w", err)
				backoff = backoff * 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
				wsc.triggerReconnect()
				continue
			}

			wsc.mu.Lock()
			wsc.conn = conn
			wsc.mu.Unlock()

			backoff = time.Second
		}
	}
}

// triggerReconnect signals the reconnection loop.
func (wsc *wsConnection) triggerReconnect() {
	select {
	case wsc.reconnectCh <- struct{}{}:
	default:
	}
}

// close closes the WebSocket connection.
func (wsc *wsConnection) close() {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	if wsc.conn != nil {
		wsc.conn.Close()
		wsc.conn = nil
	}
}

// subscribe sends a subscription message to the WebSocket.
func (wsc *wsConnection) subscribe(msg interface{}) error {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	if wsc.conn == nil {
		return fmt.Errorf("connection not established")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal subscription message: %w", err)
	}

	if err := wsc.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		return fmt.Errorf("failed to send subscription message: %w", err)
	}

	return nil
}
