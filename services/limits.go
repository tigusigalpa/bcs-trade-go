package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tigusigalpa/bcs-trade-go/models"
)

// LimitsService provides access to the Limits API.
type LimitsService struct {
	client  *http.Client
	baseURL string
}

// NewLimitsService creates a new LimitsService.
func NewLimitsService(client *http.Client, baseURL string) *LimitsService {
	return &LimitsService{
		client:  client,
		baseURL: baseURL,
	}
}

// Get retrieves the current portfolio limits.
// Docs: https://trade-api.bcs.ru/http/limits
func (s *LimitsService) Get(ctx context.Context) (*models.LimitsResponse, error) {
	url := s.baseURL + "/limits"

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

	var result models.LimitsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}
