package fanfou

import (
	"cmp"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// oauthTransport signs requests with OAuth 1.0a HMAC-SHA1.
// Form-urlencoded bodies are part of the signature.
// Any other body, including multipart, is not.
type oauthTransport struct {
	consumerKey    string
	consumerSecret string
	tokenKey       string
	tokenSecret    string
	signatureBase  *url.URL
	base           http.RoundTripper
	nonce          func() (string, error)
	now            func() time.Time
}

func (t *oauthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	form, err := signedForm(r)
	if err != nil {
		return nil, fmt.Errorf("oauth: read body: %w", err)
	}
	header, err := t.authorization(r, form)
	if err != nil {
		return nil, fmt.Errorf("oauth: %w", err)
	}
	r.Header.Set("Authorization", header)
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r)
}

func signedForm(req *http.Request) (url.Values, error) {
	if req.Body == nil || req.Method == http.MethodGet {
		return nil, nil
	}
	mediaType := req.Header.Get("Content-Type")
	if i := strings.Index(mediaType, ";"); i >= 0 {
		mediaType = mediaType[:i]
	}
	if strings.TrimSpace(mediaType) != "application/x-www-form-urlencoded" {
		return nil, nil
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	_ = req.Body.Close()
	req.Body = io.NopCloser(strings.NewReader(string(body)))
	req.ContentLength = int64(len(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(string(body))), nil
	}
	return url.ParseQuery(string(body))
}

func (t *oauthTransport) authorization(req *http.Request, form url.Values) (string, error) {
	nonceFn := t.nonce
	if nonceFn == nil {
		nonceFn = generateNonce
	}
	now := t.now
	if now == nil {
		now = time.Now
	}
	nonce, err := nonceFn()
	if err != nil {
		return "", err
	}

	oauthParams := map[string]string{
		"oauth_consumer_key":     t.consumerKey,
		"oauth_nonce":            nonce,
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        strconv.FormatInt(now().Unix(), 10),
		"oauth_version":          "1.0",
	}
	if t.tokenKey != "" {
		oauthParams["oauth_token"] = t.tokenKey
	}

	pairs := make([]pair, 0, len(oauthParams)+len(req.URL.Query())+len(form))
	for k, v := range oauthParams {
		pairs = append(pairs, pair{k, v})
	}
	pairs = append(pairs, valuePairs(req.URL.Query())...)
	pairs = append(pairs, valuePairs(form)...)

	signature := t.sign(req.Method, signatureBaseURL(req.URL, t.signatureBase), pairs)
	oauthParams["oauth_signature"] = signature

	parts := make([]string, 0, len(oauthParams))
	for k, v := range oauthParams {
		parts = append(parts, percentEncode(k)+`="`+percentEncode(v)+`"`)
	}
	sort.Strings(parts)
	return "OAuth " + strings.Join(parts, ", "), nil
}

type pair struct{ key, value string }

func valuePairs(v url.Values) []pair {
	if len(v) == 0 {
		return nil
	}
	out := make([]pair, 0, len(v))
	for k, vals := range v {
		for _, val := range vals {
			out = append(out, pair{k, val})
		}
	}
	return out
}

func (t *oauthTransport) sign(method, rawURL string, params []pair) string {
	encoded := make([]pair, len(params))
	for i, p := range params {
		encoded[i] = pair{percentEncode(p.key), percentEncode(p.value)}
	}
	slices.SortFunc(encoded, func(a, b pair) int {
		if c := cmp.Compare(a.key, b.key); c != 0 {
			return c
		}
		return cmp.Compare(a.value, b.value)
	})
	joined := make([]string, len(encoded))
	for i, p := range encoded {
		joined[i] = p.key + "=" + p.value
	}
	paramStr := strings.Join(joined, "&")
	base := strings.ToUpper(method) + "&" + percentEncode(rawURL) + "&" + percentEncode(paramStr)
	key := percentEncode(t.consumerSecret) + "&" + percentEncode(t.tokenSecret)
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(base))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func parseSignatureBase(raw string) *url.URL {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil
	}
	return u
}

func signatureBaseURL(request, override *url.URL) string {
	scheme, host := request.Scheme, request.Host
	if override != nil {
		scheme, host = override.Scheme, override.Host
	}
	return scheme + "://" + host + request.EscapedPath()
}

func percentEncode(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func generateNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}
