package fanfou

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOAuthTransportAddsAuthorizationHeader(t *testing.T) {
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()

	transport := &oauthTransport{
		consumerKey:    "ck",
		consumerSecret: "cs",
		accessToken:    "at",
		accessSecret:   "as",
		base:           http.DefaultTransport,
	}
	client := &http.Client{Transport: transport}

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/test", nil)
	require.NoError(t, err)

	_, err = client.Do(req)
	require.NoError(t, err)

	auth := captured.Header.Get("Authorization")
	assert.True(t, strings.HasPrefix(auth, "OAuth "), "Authorization header should start with 'OAuth '")
	assert.Contains(t, auth, `oauth_consumer_key="ck"`)
	assert.Contains(t, auth, "oauth_signature=")
	assert.Contains(t, auth, `oauth_signature_method="HMAC-SHA1"`)
	assert.Contains(t, auth, `oauth_token="at"`)
}

func TestPercentEncodeSpaces(t *testing.T) {
	// OAuth 1.0a requires RFC 3986: spaces must be %20, not +
	assert.Equal(t, "hello%20world", percentEncode("hello world"))
	assert.NotContains(t, percentEncode("hello world"), "+")
}
