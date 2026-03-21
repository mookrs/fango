# Fanfou Go SDK Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `fango`, a Go SDK for the Fanfou API with OAuth 1.0a signing, typed errors, and service-based API organization.

**Architecture:** A `Client` struct owns an `*http.Client` whose `Transport` is a custom `oauthTransport` that signs every request with HMAC-SHA1 before sending. API methods live on `StatusesService` and `UsersService`, both held as fields on `Client`. An internal `do()` helper handles request construction, JSON decoding, and error classification. Test helpers in `fanfou_test.go` bypass the OAuth transport (tests use a plain `httptest.Server` client); OAuth signing is tested separately in `oauth_test.go`.

**Tech Stack:** Go 1.21+, `github.com/stretchr/testify` (tests only), standard library (`net/http`, `crypto/hmac`, `crypto/sha1`, `encoding/json`, `net/http/httptest`)

---

## File Map

| File | Responsibility |
|---|---|
| `go.mod` | Module declaration, testify dependency |
| `types.go` | Status, User, all params structs |
| `errors.go` | APIError + typed subtypes, parseError() |
| `oauth.go` | oauthTransport: RoundTripper, HMAC-SHA1 signing |
| `oauth_test.go` | Tests for OAuth signing (Authorization header) |
| `fanfou.go` | Client, New(), functional options, do() |
| `fanfou_test.go` | newTestClient(), serveFixture(), serveError() shared test helpers |
| `statuses.go` | StatusesService and all 6 methods |
| `statuses_test.go` | Tests for all StatusesService methods |
| `users.go` | UsersService and all 4 methods |
| `users_test.go` | Tests for all UsersService methods |
| `testdata/statuses/home_timeline.json` | Fixture: list of 2 statuses |
| `testdata/statuses/show.json` | Fixture: single status |
| `testdata/statuses/update.json` | Fixture: newly created status |
| `testdata/users/show.json` | Fixture: single user |
| `testdata/users/search.json` | Fixture: list of 2 users |
| `testdata/users/followers.json` | Fixture: list of 2 users |

---

## Task 1: Module and Dependencies

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Initialize the Go module**

```bash
cd /Users/mookrs/projects/fango
go mod init github.com/mookrs/fango
```

Expected: `go.mod` created with `module github.com/mookrs/fango`.

- [ ] **Step 2: Add testify**

```bash
go get github.com/stretchr/testify@latest
```

Expected: `go.mod` and `go.sum` updated.

- [ ] **Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: initialize Go module with testify"
```

---

## Task 2: Data Types

**Files:**
- Create: `types.go`

- [ ] **Step 1: Write `types.go`**

```go
package fanfou

// Status represents a Fanfou status (post).
type Status struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
	Source    string `json:"source"`
	User      *User  `json:"user"`
}

// User represents a Fanfou user.
type User struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ScreenName  string `json:"screen_name"`
	Description string `json:"description"`
}

// TimelineParams are optional parameters for timeline requests.
// Nil pointer fields are omitted (API default used).
type TimelineParams struct {
	Count   *int    // number of statuses to return
	SinceID *string // return statuses newer than this ID
	MaxID   *string // return statuses older than or equal to this ID
	Page    *int    // page number
}

// UpdateParams are optional parameters for status update requests.
type UpdateParams struct {
	InReplyToID *string  // ID of status being replied to
	Lat         *float64 // latitude; must be set together with Long
	Long        *float64 // longitude; must be set together with Lat
}

// SearchParams are optional parameters for user search requests.
type SearchParams struct {
	Count *int
	Page  *int
}

// PageParams are optional parameters for paginated list requests.
type PageParams struct {
	Count *int
	Page  *int
}
```

- [ ] **Step 2: Verify it compiles**

```bash
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add types.go
git commit -m "feat: add core data types"
```

---

## Task 3: Typed Errors

**Files:**
- Create: `errors.go`
- Create: `errors_test.go`

- [ ] **Step 1: Write the failing test**

```go
// errors_test.go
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
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./... -run "TestAPIErrorMessage|TestTypedErrorsAs" -v
```

Expected: compilation error — `APIError` undefined.

- [ ] **Step 3: Write `errors.go`**

```go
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
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./... -run "TestAPIErrorMessage|TestTypedErrorsAs" -v
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add errors.go errors_test.go
git commit -m "feat: add typed error types and parseError"
```

---

## Task 4: OAuth Transport

**Files:**
- Create: `oauth.go`
- Create: `oauth_test.go`

**OAuth 1.0a signing process:**
1. Collect base parameters: `oauth_consumer_key`, `oauth_nonce`, `oauth_signature_method=HMAC-SHA1`, `oauth_timestamp`, `oauth_token`, `oauth_version=1.0`
2. Merge with request query parameters
3. RFC 3986 percent-encode all keys and values — spaces must be `%20`, NOT `+`
4. Sort pairs as `key=value`, join with `&`
5. Build base string: `METHOD&rfc3986(url)&rfc3986(paramString)`
6. Sign with HMAC-SHA1 using key `rfc3986(consumerSecret)&rfc3986(tokenSecret)`
7. Base64-encode the signature
8. Build `Authorization: OAuth key="val", ...` header (OAuth params only, not request params)

**Note on encoding:** `url.QueryEscape` encodes space as `+`, which is wrong for OAuth. Use `url.PathEscape` as the base and then replace `%2B` → `+` is NOT the fix — instead, implement RFC 3986 encoding by calling `url.QueryEscape` then replacing all `+` with `%20`.

- [ ] **Step 1: Write the failing test**

```go
// oauth_test.go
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
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./... -run "TestOAuth|TestPercentEncode" -v
```

Expected: compilation error — `oauthTransport` undefined.

- [ ] **Step 3: Write `oauth.go`**

```go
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
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./... -run "TestOAuth|TestPercentEncode" -v
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add oauth.go oauth_test.go
git commit -m "feat: add OAuth 1.0a transport with HMAC-SHA1 signing"
```

---

## Task 5: Client Core and Test Infrastructure

**Files:**
- Create: `fanfou.go`
- Create: `fanfou_test.go`
- Create: `statuses.go` (stub — will be replaced in Task 7)
- Create: `users.go` (stub — will be replaced in Task 8)

- [ ] **Step 1: Write `fanfou.go`**

```go
package fanfou

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const defaultBaseURL = "https://api.fanfou.com"

// Client is the Fanfou API client. Use New() to construct one.
type Client struct {
	baseURL    string
	httpClient *http.Client
	Statuses   *StatusesService
	Users      *UsersService
}

// Option configures a Client.
type Option func(*clientConfig)

type clientConfig struct {
	consumerKey    string
	consumerSecret string
	accessToken    string
	accessSecret   string
}

// WithConsumerKey sets the OAuth consumer key.
func WithConsumerKey(key string) Option {
	return func(c *clientConfig) { c.consumerKey = key }
}

// WithConsumerSecret sets the OAuth consumer secret.
func WithConsumerSecret(secret string) Option {
	return func(c *clientConfig) { c.consumerSecret = secret }
}

// WithAccessToken sets the OAuth access token.
func WithAccessToken(token string) Option {
	return func(c *clientConfig) { c.accessToken = token }
}

// WithAccessSecret sets the OAuth access token secret.
func WithAccessSecret(secret string) Option {
	return func(c *clientConfig) { c.accessSecret = secret }
}

// New constructs a Client with the given options.
func New(opts ...Option) *Client {
	cfg := &clientConfig{}
	for _, o := range opts {
		o(cfg)
	}

	transport := &oauthTransport{
		consumerKey:    cfg.consumerKey,
		consumerSecret: cfg.consumerSecret,
		accessToken:    cfg.accessToken,
		accessSecret:   cfg.accessSecret,
		base:           http.DefaultTransport,
	}

	c := &Client{
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Transport: transport},
	}
	c.Statuses = &StatusesService{client: c}
	c.Users = &UsersService{client: c}
	return c
}

// do executes an HTTP request, decodes a successful JSON response into out,
// and returns a typed error for non-2xx responses.
// For GET requests, params are appended as a query string.
// For all other methods, params are sent as an application/x-www-form-urlencoded body.
func (c *Client) do(method, path string, params url.Values, out any) error {
	reqURL := c.baseURL + path

	var req *http.Request
	var err error

	if strings.ToUpper(method) == http.MethodGet {
		if len(params) > 0 {
			reqURL += "?" + params.Encode()
		}
		req, err = http.NewRequest(http.MethodGet, reqURL, nil)
	} else {
		req, err = http.NewRequest(method, reqURL, strings.NewReader(params.Encode()))
		if err == nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseError(resp)
	}

	defer resp.Body.Close()
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("%s %s: decode response: %w", method, path, err)
		}
	}
	return nil
}
```

- [ ] **Step 2: Write `fanfou_test.go`**

Note: `newTestClient` replaces the `httpClient` with the test server's plain client. This intentionally bypasses OAuth signing for service-method tests. OAuth signing is tested separately in `oauth_test.go`.

```go
package fanfou

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// newTestClient starts an httptest.Server and returns a *Client whose
// baseURL points at it. The OAuth transport is bypassed — tests that need
// to verify OAuth signing should use oauth_test.go directly.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c := New()
	c.baseURL = srv.URL
	c.httpClient = srv.Client() // plain client, no OAuth transport
	return c
}

// serveFixture writes the contents of a fixture file as a JSON 200 response.
func serveFixture(t *testing.T, w http.ResponseWriter, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("serveFixture: read %s: %v", path, err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// serveError writes a JSON error body with the given HTTP status code.
func serveError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + message + `"}`))
}
```

- [ ] **Step 3: Write stub service files**

`statuses.go`:
```go
package fanfou

// StatusesService provides access to the statuses-related Fanfou API methods.
type StatusesService struct{ client *Client }
```

`users.go`:
```go
package fanfou

// UsersService provides access to the user-related Fanfou API methods.
type UsersService struct{ client *Client }
```

- [ ] **Step 4: Verify everything compiles**

```bash
go build ./...
```

Expected: No errors.

- [ ] **Step 5: Commit**

```bash
git add fanfou.go fanfou_test.go statuses.go users.go
git commit -m "feat: add Client core, functional options, and do() helper"
```

---

## Task 6: Test Fixtures

**Files:**
- Create: `testdata/statuses/home_timeline.json`
- Create: `testdata/statuses/show.json`
- Create: `testdata/statuses/update.json`
- Create: `testdata/users/show.json`
- Create: `testdata/users/search.json`
- Create: `testdata/users/followers.json`

- [ ] **Step 1: Create all fixture files**

`testdata/statuses/home_timeline.json`:
```json
[
  {
    "id": "abc123",
    "text": "Hello Fanfou",
    "created_at": "Sat Mar 21 10:00:00 +0000 2026",
    "source": "web",
    "user": {
      "id": "user1",
      "name": "Test User",
      "screen_name": "testuser",
      "description": "A test user"
    }
  },
  {
    "id": "def456",
    "text": "Second status",
    "created_at": "Sat Mar 21 09:00:00 +0000 2026",
    "source": "web",
    "user": {
      "id": "user2",
      "name": "Another User",
      "screen_name": "anotheruser",
      "description": ""
    }
  }
]
```

`testdata/statuses/show.json`:
```json
{
  "id": "abc123",
  "text": "Hello Fanfou",
  "created_at": "Sat Mar 21 10:00:00 +0000 2026",
  "source": "web",
  "user": {
    "id": "user1",
    "name": "Test User",
    "screen_name": "testuser",
    "description": "A test user"
  }
}
```

`testdata/statuses/update.json`:
```json
{
  "id": "xyz789",
  "text": "New post",
  "created_at": "Sat Mar 21 11:00:00 +0000 2026",
  "source": "fango",
  "user": {
    "id": "user1",
    "name": "Test User",
    "screen_name": "testuser",
    "description": "A test user"
  }
}
```

`testdata/users/show.json`:
```json
{
  "id": "user1",
  "name": "Test User",
  "screen_name": "testuser",
  "description": "A test user"
}
```

`testdata/users/search.json`:
```json
[
  {
    "id": "user1",
    "name": "Test User",
    "screen_name": "testuser",
    "description": "A test user"
  },
  {
    "id": "user2",
    "name": "Another User",
    "screen_name": "anotheruser",
    "description": ""
  }
]
```

`testdata/users/followers.json`:
```json
[
  {
    "id": "user3",
    "name": "Follower One",
    "screen_name": "followerone",
    "description": "First follower"
  },
  {
    "id": "user4",
    "name": "Follower Two",
    "screen_name": "followertwo",
    "description": "Second follower"
  }
]
```

- [ ] **Step 2: Commit**

```bash
git add testdata/
git commit -m "test: add JSON fixtures for API responses"
```

---

## Task 7: StatusesService

**Files:**
- Modify: `statuses.go` (replace stub with full implementation)
- Create: `statuses_test.go`

- [ ] **Step 1: Write `statuses_test.go`**

```go
package fanfou

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusesHomeTimeline(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/statuses/home_timeline.json", r.URL.Path)
		serveFixture(t, w, "testdata/statuses/home_timeline.json")
	})
	statuses, err := client.Statuses.HomeTimeline(nil)
	require.NoError(t, err)
	assert.Len(t, statuses, 2)
	assert.Equal(t, "abc123", statuses[0].ID)
}

func TestStatusesHomeTimelineParams(t *testing.T) {
	count := 5
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "5", r.URL.Query().Get("count"))
		serveFixture(t, w, "testdata/statuses/home_timeline.json")
	})
	_, err := client.Statuses.HomeTimeline(&TimelineParams{Count: &count})
	require.NoError(t, err)
}

func TestStatusesPublicTimeline(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/statuses/public_timeline.json", r.URL.Path)
		serveFixture(t, w, "testdata/statuses/home_timeline.json")
	})
	statuses, err := client.Statuses.PublicTimeline(nil)
	require.NoError(t, err)
	assert.Len(t, statuses, 2)
}

func TestStatusesUserTimeline(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/statuses/user_timeline.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/statuses/home_timeline.json")
	})
	_, err := client.Statuses.UserTimeline("testuser", nil)
	require.NoError(t, err)
}

func TestStatusesShow(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/statuses/show.json", r.URL.Path)
		assert.Equal(t, "abc123", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/statuses/show.json")
	})
	status, err := client.Statuses.Show("abc123")
	require.NoError(t, err)
	assert.Equal(t, "Hello Fanfou", status.Text)
}

func TestStatusesUpdate(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/statuses/update.json", r.URL.Path)
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "New post", r.PostFormValue("status"))
		serveFixture(t, w, "testdata/statuses/update.json")
	})
	status, err := client.Statuses.Update("New post", nil)
	require.NoError(t, err)
	assert.Equal(t, "xyz789", status.ID)
}

func TestStatusesDestroy(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/statuses/destroy.json", r.URL.Path)
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "abc123", r.PostFormValue("id"))
		serveFixture(t, w, "testdata/statuses/show.json")
	})
	status, err := client.Statuses.Destroy("abc123")
	require.NoError(t, err)
	assert.Equal(t, "abc123", status.ID)
}

func TestStatusesErrorParsing(t *testing.T) {
	tests := []struct {
		name       string
		httpStatus int
		target     any
	}{
		{"auth error", http.StatusUnauthorized, new(*AuthError)},
		{"not found", http.StatusNotFound, new(*NotFoundError)},
		{"forbidden", http.StatusForbidden, new(*ForbiddenError)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				serveError(w, tt.httpStatus, "error message")
			})
			_, err := client.Statuses.HomeTimeline(nil)
			require.Error(t, err)
			assert.True(t, errors.As(err, tt.target), "expected %T, got %T: %v", tt.target, err, err)
		})
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./... -run TestStatuses -v 2>&1 | head -20
```

Expected: compilation error — `StatusesService` has no methods.

- [ ] **Step 3: Implement `statuses.go`**

```go
package fanfou

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// StatusesService provides access to the statuses-related Fanfou API methods.
type StatusesService struct{ client *Client }

// HomeTimeline returns the 20 most recent statuses in the authenticated
// user's home timeline. Pass nil for params to use API defaults.
func (s *StatusesService) HomeTimeline(params *TimelineParams) ([]Status, error) {
	var result []Status
	err := s.client.do(http.MethodGet, "/statuses/home_timeline.json", timelineValues(params), &result)
	return result, err
}

// PublicTimeline returns the 20 most recent public statuses.
func (s *StatusesService) PublicTimeline(params *TimelineParams) ([]Status, error) {
	var result []Status
	err := s.client.do(http.MethodGet, "/statuses/public_timeline.json", timelineValues(params), &result)
	return result, err
}

// UserTimeline returns statuses for the specified user (ID or screen name).
func (s *StatusesService) UserTimeline(id string, params *TimelineParams) ([]Status, error) {
	v := timelineValues(params)
	v.Set("id", id)
	var result []Status
	err := s.client.do(http.MethodGet, "/statuses/user_timeline.json", v, &result)
	return result, err
}

// Show returns a single status by its ID.
func (s *StatusesService) Show(id string) (*Status, error) {
	v := url.Values{"id": {id}}
	var result Status
	err := s.client.do(http.MethodGet, "/statuses/show.json", v, &result)
	return &result, err
}

// Update posts a new status. Pass nil for params to use API defaults.
// If params.Lat is set, params.Long must also be set.
func (s *StatusesService) Update(status string, params *UpdateParams) (*Status, error) {
	v := url.Values{"status": {status}}
	if params != nil {
		if params.InReplyToID != nil {
			v.Set("in_reply_to_id", *params.InReplyToID)
		}
		if params.Lat != nil && params.Long != nil {
			v.Set("location", fmt.Sprintf("%f,%f", *params.Lat, *params.Long))
		}
	}
	var result Status
	err := s.client.do(http.MethodPost, "/statuses/update.json", v, &result)
	return &result, err
}

// Destroy deletes the status with the given ID. Returns the deleted status.
func (s *StatusesService) Destroy(id string) (*Status, error) {
	v := url.Values{"id": {id}}
	var result Status
	err := s.client.do(http.MethodPost, "/statuses/destroy.json", v, &result)
	return &result, err
}

// timelineValues converts TimelineParams into url.Values.
// Nil params returns empty url.Values.
func timelineValues(p *TimelineParams) url.Values {
	v := url.Values{}
	if p == nil {
		return v
	}
	if p.Count != nil {
		v.Set("count", strconv.Itoa(*p.Count))
	}
	if p.SinceID != nil {
		v.Set("since_id", *p.SinceID)
	}
	if p.MaxID != nil {
		v.Set("max_id", *p.MaxID)
	}
	if p.Page != nil {
		v.Set("page", strconv.Itoa(*p.Page))
	}
	return v
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./... -run TestStatuses -v
```

Expected: All PASS.

- [ ] **Step 5: Commit**

```bash
git add statuses.go statuses_test.go
git commit -m "feat: implement StatusesService with all 6 methods"
```

---

## Task 8: UsersService

**Files:**
- Modify: `users.go` (replace stub with full implementation)
- Create: `users_test.go`

- [ ] **Step 1: Write `users_test.go`**

```go
package fanfou

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsersShow(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/show.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/show.json")
	})
	user, err := client.Users.Show("testuser")
	require.NoError(t, err)
	assert.Equal(t, "user1", user.ID)
	assert.Equal(t, "testuser", user.ScreenName)
}

func TestUsersShowSelf(t *testing.T) {
	// Empty id string should omit the id parameter entirely.
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/show.json")
	})
	_, err := client.Users.Show("")
	require.NoError(t, err)
}

func TestUsersSearch(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/search.json", r.URL.Path)
		assert.Equal(t, "test", r.URL.Query().Get("q"))
		serveFixture(t, w, "testdata/users/search.json")
	})
	users, err := client.Users.Search("test", nil)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUsersFollowers(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/followers.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/followers.json")
	})
	users, err := client.Users.Followers("testuser", nil)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUsersFriends(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/friends.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/followers.json")
	})
	users, err := client.Users.Friends("testuser", nil)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUsersErrorParsing(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		serveError(w, http.StatusNotFound, "user not found")
	})
	_, err := client.Users.Show("ghost")
	require.Error(t, err)
	var notFoundErr *NotFoundError
	assert.True(t, errors.As(err, &notFoundErr))
	assert.Equal(t, "user not found", notFoundErr.Message)
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./... -run TestUsers -v 2>&1 | head -20
```

Expected: compilation error — `UsersService` has no methods.

- [ ] **Step 3: Implement `users.go`**

```go
package fanfou

import (
	"net/http"
	"net/url"
	"strconv"
)

// UsersService provides access to the user-related Fanfou API methods.
type UsersService struct{ client *Client }

// Show returns the user with the given ID or screen name.
// Pass an empty string to return the authenticated user.
func (u *UsersService) Show(id string) (*User, error) {
	v := url.Values{}
	if id != "" {
		v.Set("id", id)
	}
	var result User
	err := u.client.do(http.MethodGet, "/users/show.json", v, &result)
	return &result, err
}

// Search returns users matching the query string.
func (u *UsersService) Search(query string, params *SearchParams) ([]User, error) {
	v := url.Values{"q": {query}}
	if params != nil {
		if params.Count != nil {
			v.Set("count", strconv.Itoa(*params.Count))
		}
		if params.Page != nil {
			v.Set("page", strconv.Itoa(*params.Page))
		}
	}
	var result []User
	err := u.client.do(http.MethodGet, "/users/search.json", v, &result)
	return result, err
}

// Followers returns the followers of the specified user (ID or screen name).
func (u *UsersService) Followers(id string, params *PageParams) ([]User, error) {
	v := pageValues(params)
	v.Set("id", id)
	var result []User
	err := u.client.do(http.MethodGet, "/users/followers.json", v, &result)
	return result, err
}

// Friends returns the accounts the specified user (ID or screen name) follows.
func (u *UsersService) Friends(id string, params *PageParams) ([]User, error) {
	v := pageValues(params)
	v.Set("id", id)
	var result []User
	err := u.client.do(http.MethodGet, "/users/friends.json", v, &result)
	return result, err
}

// pageValues converts PageParams into url.Values.
func pageValues(p *PageParams) url.Values {
	v := url.Values{}
	if p == nil {
		return v
	}
	if p.Count != nil {
		v.Set("count", strconv.Itoa(*p.Count))
	}
	if p.Page != nil {
		v.Set("page", strconv.Itoa(*p.Page))
	}
	return v
}
```

- [ ] **Step 4: Run all tests**

```bash
go test ./... -v
```

Expected: All tests PASS.

- [ ] **Step 5: Commit**

```bash
git add users.go users_test.go
git commit -m "feat: implement UsersService with all 4 methods"
```

---

## Task 9: Final Verification

- [ ] **Step 1: Run full test suite**

```bash
go test ./... -v -count=1
```

Expected: All tests PASS, no skipped tests.

- [ ] **Step 2: Verify build and vet are clean**

```bash
go build ./... && go vet ./...
```

Expected: No errors or warnings.

- [ ] **Step 3: Check test coverage**

```bash
go test ./... -cover
```

Expected: Coverage percentage reported for each package.
