package bcstrade

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tigusigalpa/bcs-trade-go/models"
)

func setupTestServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			resp := models.TokenResponse{
				AccessToken:  "test-access-token",
				ExpiresIn:    3600,
				RefreshToken: "test-refresh-token",
				TokenType:    "bearer",
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-access-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
}

func TestNew(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	cfg := &Config{
		RefreshToken: "test-refresh-token",
		ClientID:     ClientIDRead,
		BaseURLs: BaseURLs{
			Auth:        server.URL + "/token",
			Limits:      server.URL,
			Portfolio:   server.URL,
			Information: server.URL,
			MarketData:  server.URL,
			Operations:  server.URL,
		},
	}

	ctx := context.Background()
	client, err := New(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, client)

	assert.NotNil(t, client.Information)
	assert.NotNil(t, client.Limits)
	assert.NotNil(t, client.Portfolio)
	assert.NotNil(t, client.MarketData)
	assert.NotNil(t, client.Orders)
	assert.NotNil(t, client.Deals)
	assert.NotNil(t, client.WebSocket)
}

func TestNew_NilConfig(t *testing.T) {
	ctx := context.Background()
	_, err := New(ctx, nil)
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "Config", validationErr.Field)
}

func TestNew_EmptyRefreshToken(t *testing.T) {
	cfg := &Config{
		RefreshToken: "",
		ClientID:     ClientIDRead,
	}

	ctx := context.Background()
	_, err := New(ctx, cfg)
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "RefreshToken", validationErr.Field)
}

func TestNew_DefaultValues(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	cfg := &Config{
		RefreshToken: "test-refresh-token",
		BaseURLs: BaseURLs{
			Auth: server.URL + "/token",
		},
	}

	ctx := context.Background()
	client, err := New(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, client)

	assert.Equal(t, ClientIDRead, cfg.ClientID)
	assert.Equal(t, DefaultTimeout, cfg.Timeout)
	assert.Equal(t, DefaultRetryAttempts, cfg.RetryAttempts)
	assert.Equal(t, DefaultRetryDelay, cfg.RetryDelay)
}

func TestNewConfigFromEnv_MissingToken(t *testing.T) {
	t.Setenv("BCS_TRADE_REFRESH_TOKEN", "")

	_, err := NewConfigFromEnv()
	require.Error(t, err)

	var validationErr *ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "BCS_TRADE_REFRESH_TOKEN", validationErr.Field)
}

func TestNewConfigFromEnv_Success(t *testing.T) {
	t.Setenv("BCS_TRADE_REFRESH_TOKEN", "test-token")
	t.Setenv("BCS_TRADE_CLIENT_ID", "trade-api-write")

	cfg, err := NewConfigFromEnv()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Equal(t, "test-token", cfg.RefreshToken)
	assert.Equal(t, ClientIDWrite, cfg.ClientID)
}
