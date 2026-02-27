package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/tigusigalpa/bcs-trade-go/models"
)

// InformationService provides access to the Information (Reference) API.
type InformationService struct {
	client  *http.Client
	baseURL string
}

// NewInformationService creates a new InformationService.
func NewInformationService(client *http.Client, baseURL string) *InformationService {
	return &InformationService{
		client:  client,
		baseURL: baseURL,
	}
}

// GetDailySchedule retrieves the trading schedule for a specific day.
// Docs: https://trade-api.bcs.ru/http/information/get-daily-schedule
func (s *InformationService) GetDailySchedule(ctx context.Context, classCode, ticker string) (*models.DailySchedule, error) {
	u := s.baseURL + "/trading-schedule/daily-schedule"
	params := url.Values{}
	params.Set("classCode", classCode)
	params.Set("ticker", ticker)

	req, err := http.NewRequestWithContext(ctx, "GET", u+"?"+params.Encode(), nil)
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

	var result models.DailySchedule
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetInstrumentsByISINs retrieves instruments by a list of ISINs.
// Docs: https://trade-api.bcs.ru/http/information/get-instruments-by-isins
func (s *InformationService) GetInstrumentsByISINs(ctx context.Context, isins []string) ([]models.Instrument, error) {
	u := s.baseURL + "/instruments/by-isins"
	params := url.Values{}
	for _, isin := range isins {
		params.Add("isins[]", isin)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u+"?"+params.Encode(), nil)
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

	var result models.InstrumentsByISINResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Instruments, nil
}

// GetInstrumentByTicker retrieves an instrument by ticker and class code.
// Docs: https://trade-api.bcs.ru/http/information/get-instruments-by-ticker
func (s *InformationService) GetInstrumentByTicker(ctx context.Context, classCode, ticker string) (*models.Instrument, error) {
	u := s.baseURL + "/instruments/by-ticker"
	params := url.Values{}
	params.Set("classCode", classCode)
	params.Set("ticker", ticker)

	req, err := http.NewRequestWithContext(ctx, "GET", u+"?"+params.Encode(), nil)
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

	var result models.InstrumentByTickerResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result.Instrument, nil
}

// GetInstrumentsByType retrieves instruments by type.
// Docs: https://trade-api.bcs.ru/http/information/get-instruments-by-type
func (s *InformationService) GetInstrumentsByType(ctx context.Context, instrumentType models.InstrumentType) ([]models.Instrument, error) {
	u := s.baseURL + "/instruments/by-type"
	params := url.Values{}
	params.Set("type", string(instrumentType))

	req, err := http.NewRequestWithContext(ctx, "GET", u+"?"+params.Encode(), nil)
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

	var result models.InstrumentsByTypeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Instruments, nil
}

// GetTradingStatuses retrieves trading statuses for a list of instruments.
// Docs: https://trade-api.bcs.ru/http/information/get-trading-statuses
func (s *InformationService) GetTradingStatuses(ctx context.Context, tickers, classCodes []string) ([]models.TradingStatus, error) {
	u := s.baseURL + "/trading-statuses"
	params := url.Values{}
	for _, ticker := range tickers {
		params.Add("tickers[]", ticker)
	}
	for _, classCode := range classCodes {
		params.Add("classCodes[]", classCode)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u+"?"+params.Encode(), nil)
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

	var result models.TradingStatusesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Statuses, nil
}
