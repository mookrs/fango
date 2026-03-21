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
