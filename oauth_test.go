package fanfou

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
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

	base, err := url.Parse("https://api.fanfou.com")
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

	want := signForTest(t, "GET", "https://api.fanfou.com/statuses/show.json", "cs", "as", map[string]string{
		"oauth_consumer_key":     "ck",
		"oauth_nonce":            "nonce",
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        "1000",
		"oauth_token":            "at",
		"oauth_version":          "1.0",
	})
	assert.Contains(t, header, `oauth_signature="`+percentEncode(want)+`"`)
}

func signForTest(t *testing.T, method, rawURL, consumerSecret, tokenSecret string, params map[string]string) string {
	t.Helper()
	encoded := make([]string, 0, len(params))
	for k, v := range params {
		encoded = append(encoded, percentEncode(k)+"="+percentEncode(v))
	}
	sortStrings(encoded)
	base := strings.ToUpper(method) + "&" + percentEncode(rawURL) + "&" + percentEncode(strings.Join(encoded, "&"))
	key := percentEncode(consumerSecret) + "&" + percentEncode(tokenSecret)
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(base))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
