# Fanfou Go SDK Design

**Date:** 2026-03-21
**Status:** Approved

## Overview

`fango` is a Go library/SDK that provides idiomatic access to the Fanfou API. It handles OAuth 1.0a authentication transparently, returns typed errors, and organizes API methods into domain services.

## Architecture

**Package:** `github.com/mookrs/fango`

**Module structure:**
```
fango/
├── fanfou.go         # Client struct, New(), functional options, do() helper
├── oauth.go          # OAuth 1.0a signing RoundTripper
├── errors.go         # Typed error types
├── statuses.go       # StatusesService
├── users.go          # UsersService
├── types.go          # Shared data types: Status, User, params structs
└── go.mod
```

**Client construction:**
```go
client := fanfou.New(
    fanfou.WithConsumerKey("key"),
    fanfou.WithConsumerSecret("secret"),
    fanfou.WithAccessToken("token"),
    fanfou.WithAccessSecret("secret"),
)
```

The `Client` struct holds an `*http.Client` pre-configured with OAuth signing via a custom `http.RoundTripper`. It exposes two service fields: `Statuses *StatusesService` and `Users *UsersService`. OAuth signing is transparent — every HTTP request is signed automatically without caller involvement.

## Components

### Client (`fanfou.go`)

- `Client` struct with `Statuses` and `Users` fields
- `New(opts ...Option) *Client` constructor
- Functional options: `WithConsumerKey`, `WithConsumerSecret`, `WithAccessToken`, `WithAccessSecret`
- Internal `baseURL` defaults to `https://api.fanfou.com`
- Internal `do(method, path string, params url.Values, out any) error` helper that builds and executes HTTP requests, decodes JSON responses, and converts non-2xx responses into typed errors

### OAuth Transport (`oauth.go`)

- Implements `http.RoundTripper`
- Signs each request with OAuth 1.0a (HMAC-SHA1) before sending, adding a valid `Authorization` header
- Manages consumer credentials and access token/secret
- Covered by tests that assert the `Authorization` header is present and correctly formed on outgoing requests

### StatusesService (`statuses.go`)

```go
func (s *StatusesService) HomeTimeline(params *TimelineParams) ([]Status, error)
func (s *StatusesService) PublicTimeline(params *TimelineParams) ([]Status, error)
// id: Fanfou user ID or screen name
func (s *StatusesService) UserTimeline(id string, params *TimelineParams) ([]Status, error)
func (s *StatusesService) Show(id string) (*Status, error)
func (s *StatusesService) Update(status string, params *UpdateParams) (*Status, error)
func (s *StatusesService) Destroy(id string) (*Status, error)
```

### UsersService (`users.go`)

```go
// id: Fanfou user ID or screen name; empty string returns the authenticated user
func (u *UsersService) Show(id string) (*User, error)
func (u *UsersService) Search(query string, params *SearchParams) ([]User, error)
// id: Fanfou user ID or screen name
func (u *UsersService) Followers(id string, params *PageParams) ([]User, error)
// id: Fanfou user ID or screen name
func (u *UsersService) Friends(id string, params *PageParams) ([]User, error)
```

### Data Types (`types.go`)

Struct tags map Go CamelCase fields to the snake_case JSON keys returned by the Fanfou API.

```go
type Status struct {
    ID        string  `json:"id"`
    Text      string  `json:"text"`
    CreatedAt string  `json:"created_at"`
    Source    string  `json:"source"`
    User      *User   `json:"user"`
}

type User struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    ScreenName  string `json:"screen_name"`
    Description string `json:"description"`
}
```

**Params structs** use pointer fields so callers only set what they need. Nil pointer means omit the parameter (use API default).

```go
type TimelineParams struct {
    Count   *int    // number of statuses to return
    SinceID *string // return statuses newer than this ID
    MaxID   *string // return statuses older than or equal to this ID
    Page    *int    // page number
}

type UpdateParams struct {
    InReplyToID *string // ID of status being replied to
    Lat         *float64
    Long        *float64
}

type SearchParams struct {
    Count *int
    Page  *int
}

type PageParams struct {
    Count *int
    Page  *int
}
```

## Error Handling

All errors are typed. `APIError` implements the `error` interface. Non-2xx responses are parsed and returned as the most specific matching typed error:

```go
type APIError struct {
    Code    int    // Fanfou API error code
    Message string // API error message
    HTTP    int    // HTTP status code
}

func (e *APIError) Error() string {
    return fmt.Sprintf("fanfou: %s (code %d, http %d)", e.Message, e.Code, e.HTTP)
}

type AuthError      struct{ *APIError } // 401 / OAuth failures
type RateLimitError struct{ *APIError } // 420 / rate limited
type NotFoundError  struct{ *APIError } // 404
type ForbiddenError struct{ *APIError } // 403
```

Typed API errors are returned directly (not further wrapped), so `errors.As` works without unwrapping:
```go
var rateLimitErr *fanfou.RateLimitError
if errors.As(err, &rateLimitErr) {
    // back off and retry
}
```

Network and transport errors are wrapped with context using `fmt.Errorf`:
```go
return fmt.Errorf("statuses.home_timeline: %w", err)
```

## Data Flow

1. Caller invokes a service method (e.g., `client.Statuses.HomeTimeline(nil)`)
2. Service encodes params into `url.Values` (query string for GET, POST body for POST)
3. Service calls `client.do(method, path, params, &result)`
4. `do` builds an `*http.Request` and calls `client.httpClient.Do(req)`
5. The OAuth `RoundTripper` intercepts, adds a signed `Authorization` header, then sends the request
6. `do` reads the response: on success, JSON-decodes into the target type; on non-2xx, parses the error body and returns a typed error
7. The typed result or error is returned to the caller

## Testing

Each service has a `_test.go` file. A `newTestClient` helper spins up an `httptest.Server` and returns a `*Client` pointed at it. JSON fixtures live in `testdata/`.

```go
func TestStatusesHomeTimeline(t *testing.T) {
    client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
        assert.Equal(t, "/statuses/home_timeline.json", r.URL.Path)
        serveFixture(w, "testdata/statuses/home_timeline.json")
    })
    statuses, err := client.Statuses.HomeTimeline(nil)
    require.NoError(t, err)
    assert.Len(t, statuses, 2)
}
```

Tests cover:
- Success paths with fixture responses
- Typed error parsing for each error type (401, 403, 404, 420)
- Correct parameter encoding in query strings and POST bodies
- OAuth `RoundTripper`: assert that outgoing requests carry a valid `Authorization: OAuth ...` header

No external test dependencies beyond the standard library and `testify`.

## Out of Scope (Initial Version)

- Photos, favorites, direct messages, blocks, status search (`statuses/search` endpoint)
- OAuth PIN/browser flow (callers supply pre-obtained tokens)
- Context-based cancellation
- Rate limit tracking / automatic retry
