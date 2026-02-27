package bcstrade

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

func TestTokenSource_FetchToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))

		err := r.ParseForm()
		require.NoError(t, err)

		assert.Equal(t, "trade-api-read", r.FormValue("client_id"))
		assert.Equal(t, "test-refresh-token", r.FormValue("refresh_token"))
		assert.Equal(t, "refresh_token", r.FormValue("grant_type"))

		resp := models.TokenResponse{
			AccessToken:      "test-access-token",
			ExpiresIn:        3600,
			RefreshExpiresIn: 86400,
			RefreshToken:     "new-refresh-token",
			TokenType:        "bearer",
			SessionState:     "test-session",
			Scope:            "test-scope",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	cfg := &Config{
		RefreshToken: "test-refresh-token",
		ClientID:     ClientIDRead,
		BaseURLs: BaseURLs{
			Auth: server.URL,
		},
	}

	ctx := context.Background()
	ts, err := newTokenSource(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, ts)

	token, err := ts.Token()
	require.NoError(t, err)
	assert.Equal(t, "test-access-token", token.AccessToken)
	assert.Equal(t, "bearer", token.TokenType)
}

func TestTokenSource_AutoRefresh(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		resp := models.TokenResponse{
			AccessToken:  "access-token-" + string(rune(callCount)),
			ExpiresIn:    1, // 1 second expiry
			RefreshToken: "refresh-token",
			TokenType:    "bearer",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	cfg := &Config{
		RefreshToken: "test-refresh-token",
		ClientID:     ClientIDRead,
		BaseURLs: BaseURLs{
			Auth: server.URL,
		},
	}

	ctx := context.Background()
	ts, err := newTokenSource(ctx, cfg)
	require.NoError(t, err)

	token1, err := ts.Token()
	require.NoError(t, err)

	time.Sleep(2 * time.Second)

	token2, err := ts.Token()
	require.NoError(t, err)

	assert.NotEqual(t, token1.AccessToken, token2.AccessToken)
	assert.True(t, callCount >= 2)
}

func TestTokenSource_AuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	defer server.Close()

	cfg := &Config{
		RefreshToken: "invalid-token",
		ClientID:     ClientIDRead,
		BaseURLs: BaseURLs{
			Auth: server.URL,
		},
	}

	ctx := context.Background()
	_, err := newTokenSource(ctx, cfg)
	require.Error(t, err)

	var authErr *AuthError
	assert.ErrorAs(t, err, &authErr)
}

func TestTokenSource_ConcurrentAccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := models.TokenResponse{
			AccessToken:  "test-access-token",
			ExpiresIn:    3600,
			RefreshToken: "test-refresh-token",
			TokenType:    "bearer",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	cfg := &Config{
		RefreshToken: "test-refresh-token",
		ClientID:     ClientIDRead,
		BaseURLs: BaseURLs{
			Auth: server.URL,
		},
	}

	ctx := context.Background()
	ts, err := newTokenSource(ctx, cfg)
	require.NoError(t, err)

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			token, err := ts.Token()
			assert.NoError(t, err)
			assert.NotEmpty(t, token.AccessToken)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}
