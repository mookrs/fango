package fanfou

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ErrParams is returned when a call cannot be formed.
// Length limits and numeric ranges are left to the server.
var ErrParams = errors.New("fanfou: invalid parameters")

// APIError is a non-2xx Fanfou response.
type APIError struct {
	HTTP    int
	Message string
	Request string
}

func (e *APIError) Error() string {
	if e.Request != "" {
		return fmt.Sprintf("fanfou: %s (http %d, %s)", e.Message, e.HTTP, e.Request)
	}
	return fmt.Sprintf("fanfou: %s (http %d)", e.Message, e.HTTP)
}

// BadRequestError is an HTTP 400 response.
type BadRequestError struct{ *APIError }

// AuthError is an HTTP 401 response.
type AuthError struct{ *APIError }

// ForbiddenError is an HTTP 403 response.
type ForbiddenError struct{ *APIError }

// NotFoundError is an HTTP 404 response.
type NotFoundError struct{ *APIError }

type apiErrorBody struct {
	Error   string `json:"error"`
	Request string `json:"request"`
}

func parseError(resp *http.Response) error {
	defer resp.Body.Close()

	var body apiErrorBody
	_ = json.NewDecoder(resp.Body).Decode(&body)

	message := body.Error
	if message == "" {
		message = resp.Status
	}
	base := &APIError{HTTP: resp.StatusCode, Message: message, Request: body.Request}
	switch resp.StatusCode {
	case http.StatusBadRequest:
		return &BadRequestError{base}
	case http.StatusUnauthorized:
		return &AuthError{base}
	case http.StatusForbidden:
		return &ForbiddenError{base}
	case http.StatusNotFound:
		return &NotFoundError{base}
	default:
		return base
	}
}

func wrap(method string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", method, err)
}

func required(name, value string) error {
	if value == "" {
		return fmt.Errorf("%w: %s is empty", ErrParams, name)
	}
	return nil
}
