package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tigusigalpa/bcs-trade-go/models"
)

// MarketDataService provides access to the Market Data API.
type MarketDataService struct {
	client  *http.Client
	baseURL string
}

// NewMarketDataService creates a new MarketDataService.
func NewMarketDataService(client *http.Client, baseURL string) *MarketDataService {
	return &MarketDataService{
		client:  client,
		baseURL: baseURL,
	}
}

// GetCandles retrieves historical candles (OHLCV bars) for an instrument.
// Maximum 1000 bars per request (effective from 02.03.2026).
// Use GetCandlesPaginated for larger date ranges.
// Docs: https://trade-api.bcs.ru/http/market-data/get-candles-chart
func (s *MarketDataService) GetCandles(ctx context.Context, params models.GetCandlesParams) (*models.CandlesResponse, error) {
	if err := validateCandlesParams(params); err != nil {
		return nil, err
	}

	u := s.baseURL + "/candles-chart"
	urlParams := url.Values{}
	urlParams.Set("classCode", params.ClassCode)
	urlParams.Set("ticker", params.Ticker)
	urlParams.Set("startDate", params.StartDate.Format(time.RFC3339))
	urlParams.Set("endDate", params.EndDate.Format(time.RFC3339))
	urlParams.Set("timeFrame", string(params.TimeFrame))

	req, err := http.NewRequestWithContext(ctx, "GET", u+"?"+urlParams.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result models.CandlesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetCandlesPaginated retrieves historical candles with automatic pagination.
// It splits the request into multiple sequential calls if the date range
// would exceed the 1000-bar limit, then merges the results.
func (s *MarketDataService) GetCandlesPaginated(ctx context.Context, params models.GetCandlesParams) (*models.CandlesResponse, error) {
	if err := validateCandlesParams(params); err != nil {
		return nil, err
	}

	estimatedBars := estimateBarCount(params.StartDate, params.EndDate, params.TimeFrame)
	if estimatedBars <= 1000 {
		return s.GetCandles(ctx, params)
	}

	var allBars []models.Bar
	currentStart := params.StartDate
	chunkDuration := calculateChunkDuration(params.TimeFrame)

	for currentStart.Before(params.EndDate) {
		currentEnd := currentStart.Add(chunkDuration)
		if currentEnd.After(params.EndDate) {
			currentEnd = params.EndDate
		}

		chunkParams := models.GetCandlesParams{
			ClassCode: params.ClassCode,
			Ticker:    params.Ticker,
			StartDate: currentStart,
			EndDate:   currentEnd,
			TimeFrame: params.TimeFrame,
		}

		chunk, err := s.GetCandles(ctx, chunkParams)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch chunk starting at %s: %w", currentStart.Format(time.RFC3339), err)
		}

		allBars = append(allBars, chunk.Bars...)
		currentStart = currentEnd
	}

	return &models.CandlesResponse{
		Ticker:    params.Ticker,
		ClassCode: params.ClassCode,
		StartDate: params.StartDate,
		EndDate:   params.EndDate,
		TimeFrame: params.TimeFrame,
		Bars:      allBars,
	}, nil
}

// validateCandlesParams validates the candles request parameters.
func validateCandlesParams(params models.GetCandlesParams) error {
	if params.ClassCode == "" {
		return &ValidationError{
			Field:   "ClassCode",
			Message: "classCode is required",
		}
	}
	if params.Ticker == "" {
		return &ValidationError{
			Field:   "Ticker",
			Message: "ticker is required",
		}
	}
	if params.StartDate.IsZero() {
		return &ValidationError{
			Field:   "StartDate",
			Message: "startDate is required",
		}
	}
	if params.EndDate.IsZero() {
		return &ValidationError{
			Field:   "EndDate",
			Message: "endDate is required",
		}
	}
	if params.EndDate.Before(params.StartDate) {
		return &ValidationError{
			Field:   "EndDate",
			Message: "endDate must be after startDate",
		}
	}
	if params.TimeFrame == "" {
		return &ValidationError{
			Field:   "TimeFrame",
			Message: "timeFrame is required",
		}
	}

	estimatedBars := estimateBarCount(params.StartDate, params.EndDate, params.TimeFrame)
	if estimatedBars > 1000 {
		return &ValidationError{
			Field:   "DateRange",
			Message: fmt.Sprintf("request would exceed 1000 bars limit (estimated: %d bars), use GetCandlesPaginated instead", estimatedBars),
		}
	}

	return nil
}

// estimateBarCount estimates the number of bars for a given date range and timeframe.
func estimateBarCount(start, end time.Time, timeFrame models.TimeFrame) int {
	duration := end.Sub(start)

	var barDuration time.Duration
	switch timeFrame {
	case models.TimeFrameM1:
		barDuration = time.Minute
	case models.TimeFrameM5:
		barDuration = 5 * time.Minute
	case models.TimeFrameM15:
		barDuration = 15 * time.Minute
	case models.TimeFrameM30:
		barDuration = 30 * time.Minute
	case models.TimeFrameH1:
		barDuration = time.Hour
	case models.TimeFrameH4:
		barDuration = 4 * time.Hour
	case models.TimeFrameD:
		barDuration = 24 * time.Hour
	case models.TimeFrameW:
		barDuration = 7 * 24 * time.Hour
	case models.TimeFrameMN:
		barDuration = 30 * 24 * time.Hour
	default:
		barDuration = time.Hour
	}

	estimated := int(duration / barDuration)
	return estimated
}

// calculateChunkDuration calculates the duration for each chunk to stay under 1000 bars.
func calculateChunkDuration(timeFrame models.TimeFrame) time.Duration {
	const maxBars = 900

	switch timeFrame {
	case models.TimeFrameM1:
		return time.Duration(maxBars) * time.Minute
	case models.TimeFrameM5:
		return time.Duration(maxBars) * 5 * time.Minute
	case models.TimeFrameM15:
		return time.Duration(maxBars) * 15 * time.Minute
	case models.TimeFrameM30:
		return time.Duration(maxBars) * 30 * time.Minute
	case models.TimeFrameH1:
		return time.Duration(maxBars) * time.Hour
	case models.TimeFrameH4:
		return time.Duration(maxBars) * 4 * time.Hour
	case models.TimeFrameD:
		return time.Duration(maxBars) * 24 * time.Hour
	case models.TimeFrameW:
		return time.Duration(maxBars) * 7 * 24 * time.Hour
	case models.TimeFrameMN:
		return time.Duration(maxBars) * 30 * 24 * time.Hour
	default:
		return time.Duration(maxBars) * time.Hour
	}
}

// ValidationError is returned when client-side validation fails.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("bcs-trade: validation error on field '%s': %s", e.Field, e.Message)
}
