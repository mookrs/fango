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
