package fanfou

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// oauthTransport implements http.RoundTripper and signs every request
// with OAuth 1.0a (HMAC-SHA1) before forwarding to the base transport.
type oauthTransport struct {
	consumerKey    string
	consumerSecret string
	accessToken    string
	accessSecret   string
	base           http.RoundTripper
}

func (t *oauthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())

	authHeader, err := t.buildAuthHeader(r)
	if err != nil {
		return nil, fmt.Errorf("oauth: build auth header: %w", err)
	}
	r.Header.Set("Authorization", authHeader)

	return t.base.RoundTrip(r)
}

func (t *oauthTransport) buildAuthHeader(req *http.Request) (string, error) {
	nonce, err := generateNonce()
	if err != nil {
		return "", err
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	oauthParams := map[string]string{
		"oauth_consumer_key":     t.consumerKey,
		"oauth_nonce":            nonce,
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        timestamp,
		"oauth_token":            t.accessToken,
		"oauth_version":          "1.0",
	}

	// Collect all parameters for signature (OAuth params + query params).
	allParams := make(map[string]string, len(oauthParams))
	for k, v := range oauthParams {
		allParams[k] = v
	}
	for k, vals := range req.URL.Query() {
		allParams[k] = vals[0]
	}

	signature := t.sign(req.Method, rawBaseURL(req.URL), allParams)
	oauthParams["oauth_signature"] = signature

	// Build the Authorization header value (OAuth params only, not request params).
	parts := make([]string, 0, len(oauthParams))
	for k, v := range oauthParams {
		parts = append(parts, percentEncode(k)+`="`+percentEncode(v)+`"`)
	}
	sort.Strings(parts)
	return "OAuth " + strings.Join(parts, ", "), nil
}

func (t *oauthTransport) sign(method, rawURL string, params map[string]string) string {
	pairs := make([]string, 0, len(params))
	for k, v := range params {
		pairs = append(pairs, percentEncode(k)+"="+percentEncode(v))
	}
	sort.Strings(pairs)
	paramStr := strings.Join(pairs, "&")

	baseStr := strings.ToUpper(method) + "&" +
		percentEncode(rawURL) + "&" +
		percentEncode(paramStr)

	signingKey := percentEncode(t.consumerSecret) + "&" + percentEncode(t.accessSecret)
	mac := hmac.New(sha1.New, []byte(signingKey))
	mac.Write([]byte(baseStr))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// rawBaseURL returns the URL without query string or fragment,
// as required for the OAuth signature base string.
func rawBaseURL(u *url.URL) string {
	return fmt.Sprintf("%s://%s%s", u.Scheme, u.Host, u.Path)
}

// percentEncode applies RFC 3986 percent-encoding.
// Spaces become %20 (not +), as required by OAuth 1.0a.
func percentEncode(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// generateNonce returns a random 16-byte hex string.
func generateNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}
