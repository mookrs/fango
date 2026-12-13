package fanfou

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Auth obtains request tokens and access tokens.
// It does not call the REST API. Build a Client from an access token.
type Auth struct {
	consumer      Credentials
	oauthBase     string
	signatureBase *url.URL
	base          http.RoundTripper
	timeout       *http.Client
}

// AuthOption configures an Auth.
type AuthOption func(*authConfig)

type authConfig struct {
	oauthBase          string
	oauthSignatureBase string
	httpClient         *http.Client
}

// WithOAuthBaseURL sets the origin used for request tokens, access tokens, and AuthorizeURL.
// MobileAuthorizeURL stays on m.fanfou.com. The OAuth signature base URL defaults to
// http://fanfou.com unless overridden with WithOAuthSignatureBaseURL.
func WithOAuthBaseURL(baseURL string) AuthOption {
	return func(c *authConfig) { c.oauthBase = strings.TrimRight(baseURL, "/") }
}

// WithOAuthSignatureBaseURL signs token requests as if they were sent to baseURL.
// The default is http://fanfou.com to match Fanfou's server-side verification
// even when requests travel over HTTPS. Pass "" to sign with the request URL.
func WithOAuthSignatureBaseURL(baseURL string) AuthOption {
	return func(c *authConfig) { c.oauthSignatureBase = strings.TrimRight(baseURL, "/") }
}

// WithAuthHTTPClient uses hc for token requests. Its transport is wrapped with OAuth signing.
func WithAuthHTTPClient(hc *http.Client) AuthOption {
	return func(c *authConfig) { c.httpClient = hc }
}

// NewAuth returns an Auth for the application's consumer credentials.
func NewAuth(consumer Credentials, opts ...AuthOption) *Auth {
	cfg := &authConfig{
		oauthBase:          defaultOAuthBase,
		oauthSignatureBase: defaultOAuthSignatureBase,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	base := http.RoundTripper(http.DefaultTransport)
	var timeout *http.Client
	if cfg.httpClient != nil {
		copied := *cfg.httpClient
		timeout = &copied
		if timeout.Transport != nil {
			base = timeout.Transport
		}
		timeout.Transport = nil
	}
	return &Auth{
		consumer:      consumer,
		oauthBase:     cfg.oauthBase,
		signatureBase: parseSignatureBase(cfg.oauthSignatureBase),
		base:          base,
		timeout:       timeout,
	}
}

// Client returns an API client for access.
// It reuses this Auth's connection settings. Later Client options can replace them.
func (a *Auth) Client(access Credentials, opts ...ClientOption) *Client {
	hc := &http.Client{Transport: a.base}
	if a.timeout != nil {
		copied := *a.timeout
		copied.Transport = a.base
		hc = &copied
	}
	all := append([]ClientOption{WithHTTPClient(hc)}, opts...)
	return New(a.consumer, access, all...)
}

// RequestToken asks Fanfou for an unauthorized request token.
func (a *Auth) RequestToken(ctx context.Context) (Credentials, error) {
	token, err := a.fetchToken(ctx, http.MethodGet, "/oauth/request_token", Credentials{}, nil)
	return token, wrap("Auth.RequestToken", err)
}

// AccessToken exchanges an authorized request token.
// verifier is the PIN, or the oauth_verifier from a callback. An empty verifier is omitted.
func (a *Auth) AccessToken(ctx context.Context, request Credentials, verifier string) (Credentials, error) {
	if err := required("request.Key", request.Key); err != nil {
		return Credentials{}, wrap("Auth.AccessToken", err)
	}
	if err := required("request.Secret", request.Secret); err != nil {
		return Credentials{}, wrap("Auth.AccessToken", err)
	}
	query := url.Values{}
	if verifier != "" {
		query.Set("oauth_verifier", verifier)
	}
	token, err := a.fetchToken(ctx, http.MethodGet, "/oauth/access_token", request, query)
	return token, wrap("Auth.AccessToken", err)
}

// XAuth exchanges a username and password for an access token.
func (a *Auth) XAuth(ctx context.Context, username, password string) (Credentials, error) {
	if err := required("username", username); err != nil {
		return Credentials{}, wrap("Auth.XAuth", err)
	}
	if err := required("password", password); err != nil {
		return Credentials{}, wrap("Auth.XAuth", err)
	}
	body := url.Values{
		"x_auth_mode":     {"client_auth"},
		"x_auth_username": {username},
		"x_auth_password": {password},
	}
	token, err := a.fetchToken(ctx, http.MethodPost, "/oauth/access_token", Credentials{}, body)
	return token, wrap("Auth.XAuth", err)
}

// AuthorizeURL is the browser page where the user approves request.
// Desktop clients pass callback "oob" and then read the PIN into AccessToken.
func (a *Auth) AuthorizeURL(request Credentials, callback string) string {
	return authorizeURL(a.oauthBase, request.Key, callback)
}

// MobileAuthorizeURL is the authorize page for a phone browser.
// It always uses m.fanfou.com, including when WithOAuthBaseURL changed the token host.
func (a *Auth) MobileAuthorizeURL(request Credentials, callback string) string {
	return authorizeURL(mobileAuthBase, request.Key, callback)
}

func authorizeURL(base, token, callback string) string {
	q := url.Values{}
	q.Set("oauth_token", token)
	q.Set("oauth_callback", callback)
	return base + "/oauth/authorize?" + q.Encode()
}

func (a *Auth) fetchToken(ctx context.Context, method, path string, token Credentials, params url.Values) (Credentials, error) {
	hc := &http.Client{Transport: &oauthTransport{
		consumerKey:    a.consumer.Key,
		consumerSecret: a.consumer.Secret,
		tokenKey:       token.Key,
		tokenSecret:    token.Secret,
		signatureBase:  a.signatureBase,
		base:           a.base,
	}}
	if a.timeout != nil {
		copied := *a.timeout
		copied.Transport = hc.Transport
		hc = &copied
	}

	rawURL := a.oauthBase + path
	var body io.Reader
	if method == http.MethodGet {
		if len(params) > 0 {
			rawURL += "?" + params.Encode()
		}
	} else {
		encoded := ""
		if params != nil {
			encoded = params.Encode()
		}
		body = strings.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return Credentials{}, err
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := hc.Do(req)
	if err != nil {
		return Credentials{}, err
	}
	defer drainAndClose(resp.Body)
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return Credentials{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var body apiErrorBody
		_ = json.Unmarshal(payload, &body)
		msg := body.Error
		if msg == "" {
			msg = strings.TrimSpace(string(payload))
		}
		if msg == "" {
			msg = resp.Status
		}
		reqPath := body.Request
		if reqPath == "" {
			reqPath = path
		}
		return Credentials{}, apiErrorForStatus(resp.StatusCode, msg, reqPath)
	}
	return parseCredentials(string(payload))
}

func parseCredentials(body string) (Credentials, error) {
	v, err := url.ParseQuery(strings.TrimSpace(body))
	if err != nil {
		return Credentials{}, err
	}
	key, secret := v.Get("oauth_token"), v.Get("oauth_token_secret")
	if key == "" || secret == "" {
		return Credentials{}, fmt.Errorf("oauth: token missing in %q", body)
	}
	return Credentials{Key: key, Secret: secret}, nil
}
