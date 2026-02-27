package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tigusigalpa/bcs-trade-go/models"
)

// DealsService provides access to the Deals API.
type DealsService struct {
	client  *http.Client
	baseURL string
}

// NewDealsService creates a new DealsService.
func NewDealsService(client *http.Client, baseURL string) *DealsService {
	return &DealsService{
		client:  client,
		baseURL: baseURL,
	}
}

// All retrieves all executed deals/trades.
// Docs: https://trade-api.bcs.ru/http/deals/all-deals-list
func (s *DealsService) All(ctx context.Context) ([]models.Deal, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", s.baseURL+"/deals", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(httpReq)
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

	var result models.DealsListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Deals, nil
}
