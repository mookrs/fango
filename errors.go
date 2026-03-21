package fanfou

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// APIError is the base error type for all Fanfou API errors.
type APIError struct {
	Code    int    // Fanfou API error code (falls back to HTTP status if not in response)
	Message string // human-readable error message from the API
	HTTP    int    // HTTP status code
}

func (e *APIError) Error() string {
	return fmt.Sprintf("fanfou: %s (code %d, http %d)", e.Message, e.Code, e.HTTP)
}

// AuthError is returned for 401 Unauthorized responses.
type AuthError struct{ *APIError }

// RateLimitError is returned for 420 rate-limit responses.
type RateLimitError struct{ *APIError }

// NotFoundError is returned for 404 Not Found responses.
type NotFoundError struct{ *APIError }

// ForbiddenError is returned for 403 Forbidden responses.
type ForbiddenError struct{ *APIError }

// apiErrorBody is the JSON shape of a Fanfou error response body.
type apiErrorBody struct {
	Error string `json:"error"`
	Code  int    `json:"error_code"`
}

// parseError reads an HTTP response with a non-2xx status and returns the
// appropriate typed error. The response body is always closed.
func parseError(resp *http.Response) error {
	defer resp.Body.Close()

	var body apiErrorBody
	_ = json.NewDecoder(resp.Body).Decode(&body)

	code := body.Code
	if code == 0 {
		code = resp.StatusCode
	}
	message := body.Error
	if message == "" {
		message = resp.Status
	}

	base := &APIError{Code: code, Message: message, HTTP: resp.StatusCode}
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return &AuthError{base}
	case http.StatusForbidden:
		return &ForbiddenError{base}
	case http.StatusNotFound:
		return &NotFoundError{base}
	case 420:
		return &RateLimitError{base}
	default:
		return base
	}
}
