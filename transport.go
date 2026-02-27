package bcstrade

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/oauth2"
)

// bcsTransport is a custom http.RoundTripper that injects the Bearer token
// into all requests and handles automatic token refresh on 401 responses.
type bcsTransport struct {
	base        http.RoundTripper
	tokenSource oauth2.TokenSource
}

// newTransport creates a new BCS transport with the given token source.
func newTransport(base http.RoundTripper, ts oauth2.TokenSource) *bcsTransport {
	if base == nil {
		base = http.DefaultTransport
	}
	return &bcsTransport{
		base:        base,
		tokenSource: ts,
	}
}

// RoundTrip implements http.RoundTripper.
func (t *bcsTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	reqClone := req.Clone(req.Context())
	reqClone.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err := t.base.RoundTrip(reqClone)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()

		if bts, ok := t.tokenSource.(*bcsTokenSource); ok {
			bts.mu.Lock()
			bts.token = nil
			bts.mu.Unlock()
		}

		token, err = t.tokenSource.Token()
		if err != nil {
			return nil, &AuthError{
				Message: fmt.Sprintf("failed to refresh token after 401: %v", err),
			}
		}

		reqRetry := req.Clone(req.Context())
		reqRetry.Header.Set("Authorization", "Bearer "+token.AccessToken)

		resp, err = t.base.RoundTrip(reqRetry)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusUnauthorized {
			resp.Body.Close()
			return nil, &AuthError{
				Message: "authentication failed after token refresh",
			}
		}
	}

	if resp.StatusCode == http.StatusForbidden {
		return resp, &ForbiddenError{
			Message: "access denied, check your ClientID scope (read vs write)",
		}
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := 0
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if seconds, err := strconv.Atoi(ra); err == nil {
				retryAfter = seconds
			}
		}
		return resp, &RateLimitError{
			RetryAfter: retryAfter,
		}
	}

	return resp, nil
}

// doRequest is a helper function to perform an HTTP request with proper error handling.
func doRequest(ctx context.Context, client *http.Client, req *http.Request) (*http.Response, error) {
	req = req.WithContext(ctx)

	resp, err := client.Do(req)
	if err != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return nil, fmt.Errorf("request failed: %w", err)
		}
	}

	return resp, nil
}

// retryableRequest performs a request with retry logic for transient errors.
func retryableRequest(ctx context.Context, client *http.Client, req *http.Request, attempts int, delay time.Duration) (*http.Response, error) {
	var lastErr error

	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, err := doRequest(ctx, client, req)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		if _, ok := err.(*AuthError); ok {
			return nil, err
		}
		if _, ok := err.(*ForbiddenError); ok {
			return nil, err
		}
		if _, ok := err.(*RateLimitError); ok {
			return nil, err
		}
	}

	return nil, fmt.Errorf("request failed after %d attempts: %w", attempts, lastErr)
}
