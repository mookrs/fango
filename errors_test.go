package fanfou

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIErrorMessage(t *testing.T) {
	err := &APIError{Message: "Not found", HTTP: 404, Request: "/statuses/show.json"}
	assert.Equal(t, "fanfou: Not found (http 404, /statuses/show.json)", err.Error())
}

func TestTypedErrorsAs(t *testing.T) {
	var bad *BadRequestError
	var authErr *AuthError
	var notFoundErr *NotFoundError
	var forbiddenErr *ForbiddenError

	assert.True(t, errors.As(&BadRequestError{&APIError{HTTP: 400}}, &bad))
	assert.True(t, errors.As(&AuthError{&APIError{HTTP: 401}}, &authErr))
	assert.True(t, errors.As(&NotFoundError{&APIError{HTTP: 404}}, &notFoundErr))
	assert.True(t, errors.As(&ForbiddenError{&APIError{HTTP: 403}}, &forbiddenErr))
	assert.False(t, errors.As(&APIError{HTTP: 500}, &authErr))
}

func TestTypedErrorsUnwrapToAPIError(t *testing.T) {
	cases := []struct {
		err  error
		http int
	}{
		{wrap("M", &BadRequestError{&APIError{HTTP: 400, Message: "bad"}}), 400},
		{wrap("M", &AuthError{&APIError{HTTP: 401, Message: "auth"}}), 401},
		{wrap("M", &ForbiddenError{&APIError{HTTP: 403, Message: "no"}}), 403},
		{wrap("M", &NotFoundError{&APIError{HTTP: 404, Message: "missing"}}), 404},
	}
	for _, tc := range cases {
		var apiErr *APIError
		assert.True(t, errors.As(tc.err, &apiErr))
		assert.Equal(t, tc.http, apiErr.HTTP)
	}

	var nilAPI *APIError
	assert.False(t, errors.As(&NotFoundError{}, &nilAPI))
}
