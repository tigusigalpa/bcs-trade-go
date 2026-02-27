package bcstrade

import "fmt"

// APIError represents a non-2xx response from the BCS Trade API.
type APIError struct {
	StatusCode int
	Body       string
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("bcs-trade: API error %d: %s", e.StatusCode, e.Message)
}

// AuthError is returned when authentication fails (HTTP 401) or the
// refresh token has expired. The user must obtain a new refresh token
// from the BCS Mir Investitsiy web interface.
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("bcs-trade: authentication error: %s", e.Message)
}

// RateLimitError is returned when the API responds with HTTP 429.
// RetryAfter contains the value of the Retry-After header if present.
type RateLimitError struct {
	RetryAfter int
}

func (e *RateLimitError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("bcs-trade: rate limit exceeded, retry after %d seconds", e.RetryAfter)
	}
	return "bcs-trade: rate limit exceeded"
}

// ForbiddenError is returned when the API responds with HTTP 403.
// This typically means the configured ClientID does not have the required scope.
type ForbiddenError struct {
	Message string
}

func (e *ForbiddenError) Error() string {
	return fmt.Sprintf("bcs-trade: forbidden: %s (check your ClientID scope)", e.Message)
}

// ValidationError is returned when client-side validation of request
// parameters fails before the HTTP request is made.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("bcs-trade: validation error on field '%s': %s", e.Field, e.Message)
}
