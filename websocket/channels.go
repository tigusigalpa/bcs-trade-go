package websocket

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tigusigalpa/bcs-trade-go/models"
)

// Quotes subscribes to real-time quote updates for the given instruments.
// instruments should be in the format "CLASSCODE:TICKER", e.g. "TQBR:SBER".
// Returns a channel of QuoteMessage and a channel for errors.
// The subscription is active until the provided context is cancelled.
func (c *WSClient) Quotes(ctx context.Context, instruments []string) (<-chan *models.QuoteMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.Quotes)
	if err != nil {
		return nil, nil, err
	}

	subMsg := map[string]interface{}{
		"action":      "subscribe",
		"instruments": instruments,
	}

	if err := conn.subscribe(subMsg); err != nil {
		conn.cancel()
		return nil, nil, err
	}

	dataCh := make(chan *models.QuoteMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.QuoteMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse quote message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// OrderBook subscribes to real-time order book (Level 2) updates.
func (c *WSClient) OrderBook(ctx context.Context, classCode, ticker string) (<-chan *models.OrderBookMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.OrderBook)
	if err != nil {
		return nil, nil, err
	}

	subMsg := map[string]interface{}{
		"action":    "subscribe",
		"classCode": classCode,
		"ticker":    ticker,
	}

	if err := conn.subscribe(subMsg); err != nil {
		conn.cancel()
		return nil, nil, err
	}

	dataCh := make(chan *models.OrderBookMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.OrderBookMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse order book message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// LastCandle subscribes to real-time last candle updates.
func (c *WSClient) LastCandle(ctx context.Context, classCode, ticker string, timeFrame models.TimeFrame) (<-chan *models.CandleMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.LastCandle)
	if err != nil {
		return nil, nil, err
	}

	subMsg := map[string]interface{}{
		"action":    "subscribe",
		"classCode": classCode,
		"ticker":    ticker,
		"timeFrame": string(timeFrame),
	}

	if err := conn.subscribe(subMsg); err != nil {
		conn.cancel()
		return nil, nil, err
	}

	dataCh := make(chan *models.CandleMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.CandleMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse candle message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// AllTrades subscribes to the anonymous trades (tape) stream.
func (c *WSClient) AllTrades(ctx context.Context, classCode, ticker string) (<-chan *models.TradeMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.AllTrades)
	if err != nil {
		return nil, nil, err
	}

	subMsg := map[string]interface{}{
		"action":    "subscribe",
		"classCode": classCode,
		"ticker":    ticker,
	}

	if err := conn.subscribe(subMsg); err != nil {
		conn.cancel()
		return nil, nil, err
	}

	dataCh := make(chan *models.TradeMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.TradeMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse trade message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// Portfolio subscribes to real-time portfolio updates.
func (c *WSClient) Portfolio(ctx context.Context) (<-chan *models.PortfolioMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.Portfolio)
	if err != nil {
		return nil, nil, err
	}

	dataCh := make(chan *models.PortfolioMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.PortfolioMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse portfolio message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// Limits subscribes to real-time limit updates.
func (c *WSClient) Limits(ctx context.Context) (<-chan *models.LimitsMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.Limits)
	if err != nil {
		return nil, nil, err
	}

	dataCh := make(chan *models.LimitsMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.LimitsMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse limits message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// MarginalIndicators subscribes to real-time marginal indicator updates.
func (c *WSClient) MarginalIndicators(ctx context.Context) (<-chan *models.MarginalIndicatorsMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.MarginalIndicators)
	if err != nil {
		return nil, nil, err
	}

	dataCh := make(chan *models.MarginalIndicatorsMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.MarginalIndicatorsMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse marginal indicators message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// OrderExecutionStatus subscribes to real-time order execution status updates.
func (c *WSClient) OrderExecutionStatus(ctx context.Context) (<-chan *models.OrderExecutionMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.OrderExecution)
	if err != nil {
		return nil, nil, err
	}

	dataCh := make(chan *models.OrderExecutionMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.OrderExecutionMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse order execution message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}

// TransactionStatus subscribes to real-time transaction status updates.
func (c *WSClient) TransactionStatus(ctx context.Context) (<-chan *models.TransactionStatusMessage, <-chan error, error) {
	conn, err := c.newConnection(ctx, c.urls.TransactionStatus)
	if err != nil {
		return nil, nil, err
	}

	dataCh := make(chan *models.TransactionStatusMessage, 100)
	errCh := make(chan error, 10)

	go func() {
		defer close(dataCh)
		defer close(errCh)
		defer conn.cancel()

		for {
			select {
			case <-ctx.Done():
				return
			case data := <-conn.dataCh:
				var msg models.TransactionStatusMessage
				if err := json.Unmarshal(data, &msg); err != nil {
					errCh <- fmt.Errorf("failed to parse transaction status message: %w", err)
					continue
				}
				select {
				case dataCh <- &msg:
				case <-ctx.Done():
					return
				}
			case err := <-conn.errCh:
				select {
				case errCh <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return dataCh, errCh, nil
}
