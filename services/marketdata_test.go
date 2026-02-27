package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tigusigalpa/bcs-trade-go/models"
)

func TestMarketDataService_GetCandles(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/candles-chart", r.URL.Path)

		query := r.URL.Query()
		assert.Equal(t, "TQBR", query.Get("classCode"))
		assert.Equal(t, "SBER", query.Get("ticker"))
		assert.Equal(t, "H1", query.Get("timeFrame"))

		resp := models.CandlesResponse{
			Ticker:    "SBER",
			ClassCode: "TQBR",
			TimeFrame: models.TimeFrameH1,
			Bars: []models.Bar{
				{
					Open:   250.0,
					High:   252.0,
					Low:    249.0,
					Close:  251.0,
					Volume: 1000000,
					Time:   time.Now(),
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	service := NewMarketDataService(http.DefaultClient, server.URL)

	params := models.GetCandlesParams{
		ClassCode: "TQBR",
		Ticker:    "SBER",
		StartDate: time.Now().AddDate(0, 0, -1),
		EndDate:   time.Now(),
		TimeFrame: models.TimeFrameH1,
	}

	ctx := context.Background()
	resp, err := service.GetCandles(ctx, params)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, "SBER", resp.Ticker)
	assert.Equal(t, "TQBR", resp.ClassCode)
	assert.Len(t, resp.Bars, 1)
	assert.Equal(t, 250.0, resp.Bars[0].Open)
}

func TestMarketDataService_GetCandles_ValidationError(t *testing.T) {
	service := NewMarketDataService(http.DefaultClient, "http://localhost")

	params := models.GetCandlesParams{
		ClassCode: "",
		Ticker:    "SBER",
		StartDate: time.Now(),
		EndDate:   time.Now(),
		TimeFrame: models.TimeFrameH1,
	}

	ctx := context.Background()
	_, err := service.GetCandles(ctx, params)
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "ClassCode", validationErr.Field)
}

func TestMarketDataService_GetCandles_ExceedsLimit(t *testing.T) {
	service := NewMarketDataService(http.DefaultClient, "http://localhost")

	params := models.GetCandlesParams{
		ClassCode: "TQBR",
		Ticker:    "SBER",
		StartDate: time.Now().AddDate(0, 0, -100),
		EndDate:   time.Now(),
		TimeFrame: models.TimeFrameM1,
	}

	ctx := context.Background()
	_, err := service.GetCandles(ctx, params)
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Contains(t, validationErr.Message, "1000 bars limit")
}

func TestEstimateBarCount(t *testing.T) {
	tests := []struct {
		name      string
		start     time.Time
		end       time.Time
		timeFrame models.TimeFrame
		expected  int
	}{
		{
			name:      "1 hour timeframe, 24 hours",
			start:     time.Now().Add(-24 * time.Hour),
			end:       time.Now(),
			timeFrame: models.TimeFrameH1,
			expected:  24,
		},
		{
			name:      "1 day timeframe, 30 days",
			start:     time.Now().AddDate(0, 0, -30),
			end:       time.Now(),
			timeFrame: models.TimeFrameD,
			expected:  30,
		},
		{
			name:      "1 minute timeframe, 1 hour",
			start:     time.Now().Add(-1 * time.Hour),
			end:       time.Now(),
			timeFrame: models.TimeFrameM1,
			expected:  60,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := estimateBarCount(tt.start, tt.end, tt.timeFrame)
			assert.InDelta(t, tt.expected, result, 2)
		})
	}
}
