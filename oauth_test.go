package fanfou

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPercentEncodeSpaces(t *testing.T) {
	assert.Equal(t, "hello%20world", percentEncode("hello world"))
	assert.NotContains(t, percentEncode("hello world"), "+")
}

func TestOAuthSignsQueryAndForm(t *testing.T) {
	var getHeader, postHeader, uploadHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get":
			getHeader = r.Header.Get("Authorization")
		case "/post":
			postHeader = r.Header.Get("Authorization")
			body, _ := io.ReadAll(r.Body)
			if string(body) != "status=hi+there" {
				t.Errorf("post body = %q", body)
			}
		case "/upload":
			uploadHeader = r.Header.Get("Authorization")
			_, _ = io.ReadAll(r.Body)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	fixed := time.Unix(1_000, 0)
	transport := &oauthTransport{
		consumerKey:    "ck",
		consumerSecret: "cs",
		tokenKey:       "at",
		tokenSecret:    "as",
		base:           http.DefaultTransport,
		nonce:          func() (string, error) { return "nonce", nil },
		now:            func() time.Time { return fixed },
	}
	client := &http.Client{Transport: transport}

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/get?count=2", nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	resp.Body.Close()

	rawURL := srv.URL + "/get"
	want := signForTest(t, "GET", rawURL, "cs", "as", map[string]string{
		"count":                  "2",
		"oauth_consumer_key":     "ck",
		"oauth_nonce":            "nonce",
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        "1000",
		"oauth_token":            "at",
		"oauth_version":          "1.0",
	})
	assert.Contains(t, getHeader, `oauth_signature="`+percentEncode(want)+`"`)
	assert.Contains(t, getHeader, `oauth_consumer_key="ck"`)

	form := strings.NewReader("status=hi+there")
	req, err = http.NewRequest(http.MethodPost, srv.URL+"/post", form)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = client.Do(req)
	require.NoError(t, err)
	resp.Body.Close()
	postWant := signForTest(t, "POST", srv.URL+"/post", "cs", "as", map[string]string{
		"status":                 "hi there",
		"oauth_consumer_key":     "ck",
		"oauth_nonce":            "nonce",
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        "1000",
		"oauth_token":            "at",
		"oauth_version":          "1.0",
	})
	assert.Contains(t, postHeader, `oauth_signature="`+percentEncode(postWant)+`"`)
	assert.NotEqual(t, want, postWant)

	var body strings.Builder
	mw := multipart.NewWriter(&body)
	require.NoError(t, mw.WriteField("status", "hi there"))
	part, err := mw.CreateFormFile("photo", "a.jpg")
	require.NoError(t, err)
	_, err = part.Write([]byte("bytes"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())
	req, err = http.NewRequest(http.MethodPost, srv.URL+"/upload", strings.NewReader(body.String()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err = client.Do(req)
	require.NoError(t, err)
	resp.Body.Close()
	uploadWant := signForTest(t, "POST", srv.URL+"/upload", "cs", "as", map[string]string{
		"oauth_consumer_key":     "ck",
		"oauth_nonce":            "nonce",
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        "1000",
		"oauth_token":            "at",
		"oauth_version":          "1.0",
	})
	assert.Contains(t, uploadHeader, `oauth_signature="`+percentEncode(uploadWant)+`"`)
}

func TestSignatureHostOverride(t *testing.T) {
	var header string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	base, err := url.Parse("http://api.fanfou.com")
	require.NoError(t, err)
	transport := &oauthTransport{
		consumerKey: "ck", consumerSecret: "cs", tokenKey: "at", tokenSecret: "as",
		signatureBase: base,
		base:          http.DefaultTransport,
		nonce:         func() (string, error) { return "nonce", nil },
		now:           func() time.Time { return time.Unix(1000, 0) },
	}
	client := &http.Client{Transport: transport}
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/statuses/show.json", nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	resp.Body.Close()

	want := signForTest(t, "GET", "http://api.fanfou.com/statuses/show.json", "cs", "as", map[string]string{
		"oauth_consumer_key":     "ck",
		"oauth_nonce":            "nonce",
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        "1000",
		"oauth_token":            "at",
		"oauth_version":          "1.0",
	})
	assert.Contains(t, header, `oauth_signature="`+percentEncode(want)+`"`)
}

func TestDefaultClientSignatureBaseIsHTTP(t *testing.T) {
	tests := []struct {
		name           string
		opts           []ClientOption
		wantRequestURL string
		wantSignURL    string
	}{
		{
			name:           "defaults send HTTPS and sign HTTP",
			wantRequestURL: "https://api.fanfou.com/statuses/home_timeline.json",
			wantSignURL:    "http://api.fanfou.com/statuses/home_timeline.json",
		},
		{
			name:           "custom signature base overrides default",
			opts:           []ClientOption{WithBaseURL("https://proxy.example.com"), WithSignatureBaseURL("https://api.fanfou.com")},
			wantRequestURL: "https://proxy.example.com/statuses/home_timeline.json",
			wantSignURL:    "https://api.fanfou.com/statuses/home_timeline.json",
		},
		{
			name:           "empty signature base follows request URL",
			opts:           []ClientOption{WithBaseURL("https://proxy.example.com"), WithSignatureBaseURL("")},
			wantRequestURL: "https://proxy.example.com/statuses/home_timeline.json",
			wantSignURL:    "https://proxy.example.com/statuses/home_timeline.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotURL, gotAuth string
			hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				gotURL = req.URL.String()
				gotAuth = req.Header.Get("Authorization")
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Body:       io.NopCloser(strings.NewReader(`[]`)),
					Header:     make(http.Header),
				}, nil
			})}
			opts := append([]ClientOption{WithHTTPClient(hc)}, tt.opts...)
			client := New(Credentials{Key: "ck", Secret: "cs"}, Credentials{Key: "at", Secret: "as"}, opts...)
			_, err := client.Statuses.HomeTimeline(context.Background(), TimelineParams{})
			require.NoError(t, err)

			assert.Equal(t, tt.wantRequestURL, gotURL)
			oauthFields := parseOAuthHeader(t, gotAuth)
			wantSig := signForTest(t, http.MethodGet, tt.wantSignURL, "cs", "as", map[string]string{
				"oauth_consumer_key":     "ck",
				"oauth_nonce":            oauthFields["oauth_nonce"],
				"oauth_signature_method": "HMAC-SHA1",
				"oauth_timestamp":        oauthFields["oauth_timestamp"],
				"oauth_token":            "at",
				"oauth_version":          "1.0",
			})
			assert.Equal(t, wantSig, oauthFields["oauth_signature"])
		})
	}
}

func TestDefaultAuthSignatureBaseIsHTTP(t *testing.T) {
	tests := []struct {
		name           string
		opts           []AuthOption
		wantRequestURL string
		wantSignURL    string
	}{
		{
			name:           "defaults send HTTPS and sign HTTP",
			wantRequestURL: "https://fanfou.com/oauth/request_token",
			wantSignURL:    "http://fanfou.com/oauth/request_token",
		},
		{
			name:           "proxy base keeps default HTTP fanfou signature",
			opts:           []AuthOption{WithOAuthBaseURL("https://proxy.example.com")},
			wantRequestURL: "https://proxy.example.com/oauth/request_token",
			wantSignURL:    "http://fanfou.com/oauth/request_token",
		},
		{
			name:           "WithOAuthSignatureBaseURL overrides signature base",
			opts:           []AuthOption{WithOAuthBaseURL("https://proxy.example.com"), WithOAuthSignatureBaseURL("https://sig.example.com")},
			wantRequestURL: "https://proxy.example.com/oauth/request_token",
			wantSignURL:    "https://sig.example.com/oauth/request_token",
		},
		{
			name:           "empty WithOAuthSignatureBaseURL follows request URL",
			opts:           []AuthOption{WithOAuthBaseURL("https://proxy.example.com"), WithOAuthSignatureBaseURL("")},
			wantRequestURL: "https://proxy.example.com/oauth/request_token",
			wantSignURL:    "https://proxy.example.com/oauth/request_token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotURL, gotAuth string
			hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				gotURL = req.URL.String()
				gotAuth = req.Header.Get("Authorization")
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Body:       io.NopCloser(strings.NewReader("oauth_token=tk&oauth_token_secret=ts")),
					Header:     make(http.Header),
				}, nil
			})}
			opts := append([]AuthOption{WithAuthHTTPClient(hc)}, tt.opts...)
			auth := NewAuth(Credentials{Key: "ck", Secret: "cs"}, opts...)
			_, err := auth.RequestToken(context.Background())
			require.NoError(t, err)

			assert.Equal(t, tt.wantRequestURL, gotURL)
			oauthFields := parseOAuthHeader(t, gotAuth)
			wantSig := signForTest(t, http.MethodGet, tt.wantSignURL, "cs", "", map[string]string{
				"oauth_consumer_key":     "ck",
				"oauth_nonce":            oauthFields["oauth_nonce"],
				"oauth_signature_method": "HMAC-SHA1",
				"oauth_timestamp":        oauthFields["oauth_timestamp"],
				"oauth_version":          "1.0",
			})
			assert.Equal(t, wantSig, oauthFields["oauth_signature"])
		})
	}
}

func parseOAuthHeader(t *testing.T, header string) map[string]string {
	t.Helper()
	raw, ok := strings.CutPrefix(header, "OAuth ")
	require.True(t, ok, "header = %q", header)
	out := make(map[string]string)
	for _, part := range strings.Split(raw, ", ") {
		k, v, found := strings.Cut(part, "=")
		require.True(t, found, "part = %q", part)
		v = strings.Trim(v, `"`)
		unescaped, err := url.QueryUnescape(v)
		require.NoError(t, err)
		out[k] = unescaped
	}
	return out
}

func TestOAuthSignParameterSorting(t *testing.T) {
	tr := &oauthTransport{consumerSecret: "cs", tokenSecret: "as"}
	got := tr.sign(http.MethodGet, "https://api.fanfou.com/test.json", []pair{
		{"a1", "2"},
		{"a", "1"},
		{"a", "0"},
	})
	// RFC 5849 §3.4.1.3.2 sorts by (encoded key, encoded value): a=0 & a=1 & a1=2.
	paramStr := "a=0&a=1&a1=2"
	base := "GET&" + percentEncode("https://api.fanfou.com/test.json") + "&" + percentEncode(paramStr)
	mac := hmac.New(sha1.New, []byte("cs&as"))
	mac.Write([]byte(base))
	want := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	assert.Equal(t, want, got)
}

func TestSignatureBaseURLUsesEscapedPath(t *testing.T) {
	reqURL, err := url.Parse("https://proxy.example.com/favorites/hello%20world.json?page=1")
	require.NoError(t, err)
	assert.Equal(t, "https://proxy.example.com/favorites/hello%20world.json", signatureBaseURL(reqURL, nil))

	override, err := url.Parse("https://api.fanfou.com")
	require.NoError(t, err)
	assert.Equal(t, "https://api.fanfou.com/favorites/hello%20world.json", signatureBaseURL(reqURL, override))
}

func signForTest(t *testing.T, method, rawURL, consumerSecret, tokenSecret string, params map[string]string) string {
	t.Helper()
	pairs := make([]pair, 0, len(params))
	for k, v := range params {
		pairs = append(pairs, pair{percentEncode(k), percentEncode(v)})
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if c := cmp.Compare(a.key, b.key); c != 0 {
			return c
		}
		return cmp.Compare(a.value, b.value)
	})
	encoded := make([]string, len(pairs))
	for i, p := range pairs {
		encoded[i] = p.key + "=" + p.value
	}
	base := strings.ToUpper(method) + "&" + percentEncode(rawURL) + "&" + percentEncode(strings.Join(encoded, "&"))
	key := percentEncode(consumerSecret) + "&" + percentEncode(tokenSecret)
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(base))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
