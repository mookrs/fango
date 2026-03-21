package fanfou

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIErrorMessage(t *testing.T) {
	err := &APIError{Code: 100, Message: "Not found", HTTP: 404}
	assert.Equal(t, "fanfou: Not found (code 100, http 404)", err.Error())
}

func TestTypedErrorsAs(t *testing.T) {
	var authErr *AuthError
	var rateLimitErr *RateLimitError
	var notFoundErr *NotFoundError
	var forbiddenErr *ForbiddenError

	assert.True(t, errors.As(&AuthError{&APIError{HTTP: 401}}, &authErr))
	assert.True(t, errors.As(&RateLimitError{&APIError{HTTP: 420}}, &rateLimitErr))
	assert.True(t, errors.As(&NotFoundError{&APIError{HTTP: 404}}, &notFoundErr))
	assert.True(t, errors.As(&ForbiddenError{&APIError{HTTP: 403}}, &forbiddenErr))
}
