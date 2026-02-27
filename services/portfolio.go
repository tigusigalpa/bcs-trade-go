package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tigusigalpa/bcs-trade-go/models"
)

// PortfolioService provides access to the Portfolio API.
type PortfolioService struct {
	client  *http.Client
	baseURL string
}

// NewPortfolioService creates a new PortfolioService.
func NewPortfolioService(client *http.Client, baseURL string) *PortfolioService {
	return &PortfolioService{
		client:  client,
		baseURL: baseURL,
	}
}

// Get retrieves the current portfolio data.
// Docs: https://trade-api.bcs.ru/http/portfolio
func (s *PortfolioService) Get(ctx context.Context) (*models.PortfolioResponse, error) {
	url := s.baseURL + "/portfolio"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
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

	var result models.PortfolioResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}
