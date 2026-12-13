// Package fanfou is a client for the Fanfou v1 API.
package fanfou

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

const (
	defaultAPIBase            = "https://api.fanfou.com"
	defaultAPISignatureBase   = "http://api.fanfou.com"
	defaultOAuthBase          = "https://fanfou.com"
	defaultOAuthSignatureBase = "http://fanfou.com"
	mobileAuthBase            = "https://m.fanfou.com"
)

// Credentials is a consumer key pair, a request token, or an access token.
type Credentials struct {
	Key    string
	Secret string
}

// Client calls the Fanfou API for one access token.
// The token does not change after New returns.
type Client struct {
	baseURL    string
	httpClient *http.Client

	Statuses       *StatusesService
	Users          *UsersService
	Friendships    *FriendshipsService
	DirectMessages *DirectMessagesService
	Favorites      *FavoritesService
	Photos         *PhotosService
	Account        *AccountService
	Blocks         *BlocksService
	SavedSearches  *SavedSearchesService
	Search         *SearchService
	Trends         *TrendsService
}

// ClientOption configures a Client.
type ClientOption func(*clientConfig)

type clientConfig struct {
	baseURL       string
	signatureBase string
	httpClient    *http.Client
}

// WithBaseURL sets the API origin. The OAuth signature base URL defaults to
// http://api.fanfou.com unless overridden with WithSignatureBaseURL.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *clientConfig) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithSignatureBaseURL signs requests as if they were sent to baseURL.
// The default is http://api.fanfou.com to match Fanfou's server-side verification
// even when requests travel over HTTPS. Pass "" to sign with the request URL.
func WithSignatureBaseURL(baseURL string) ClientOption {
	return func(c *clientConfig) { c.signatureBase = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient uses hc for connections. Its transport is wrapped with OAuth signing.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *clientConfig) { c.httpClient = hc }
}

// New returns a client that signs as consumer with access.
func New(consumer, access Credentials, opts ...ClientOption) *Client {
	cfg := &clientConfig{
		baseURL:       defaultAPIBase,
		signatureBase: defaultAPISignatureBase,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	base := http.RoundTripper(http.DefaultTransport)
	hc := &http.Client{}
	if cfg.httpClient != nil {
		copied := *cfg.httpClient
		hc = &copied
		if hc.Transport != nil {
			base = hc.Transport
		}
	}
	hc.Transport = &oauthTransport{
		consumerKey:    consumer.Key,
		consumerSecret: consumer.Secret,
		tokenKey:       access.Key,
		tokenSecret:    access.Secret,
		signatureBase:  parseSignatureBase(cfg.signatureBase),
		base:           base,
	}

	c := &Client{baseURL: cfg.baseURL, httpClient: hc}
	c.Statuses = &StatusesService{client: c}
	c.Users = &UsersService{client: c}
	c.Friendships = &FriendshipsService{client: c}
	c.DirectMessages = &DirectMessagesService{client: c}
	c.Favorites = &FavoritesService{client: c}
	c.Photos = &PhotosService{client: c}
	c.Account = &AccountService{client: c}
	c.Blocks = &BlocksService{client: c}
	c.SavedSearches = &SavedSearchesService{client: c}
	c.Search = &SearchService{client: c}
	c.Trends = &TrendsService{client: c}
	return c
}

// Get calls path with a JSON query. path has no .json suffix.
// The response is decoded into out when out is non-nil.
func (c *Client) Get(ctx context.Context, path string, params url.Values, out any) error {
	return wrap("Client.Get", c.do(ctx, http.MethodGet, path, params, out))
}

// Post calls path with a form body. path has no .json suffix.
func (c *Client) Post(ctx context.Context, path string, params url.Values, out any) error {
	return wrap("Client.Post", c.do(ctx, http.MethodPost, path, params, out))
}

func (c *Client) call(ctx context.Context, name, method, path string, params url.Values, out any) error {
	return wrap(name, c.do(ctx, method, path, params, out))
}

func (c *Client) do(ctx context.Context, method, path string, params url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint(path), nil)
	if err != nil {
		return err
	}
	if params == nil {
		params = url.Values{}
	}
	if method == http.MethodGet {
		if len(params) > 0 {
			req.URL.RawQuery = params.Encode()
		}
	} else {
		encoded := params.Encode()
		req.Body = io.NopCloser(strings.NewReader(encoded))
		req.ContentLength = int64(len(encoded))
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader(encoded)), nil
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return c.decode(req, out)
}

func (c *Client) upload(ctx context.Context, name, path, field, filename string, r io.Reader, params url.Values, out any) error {
	if err := required(field, filename); err != nil {
		return wrap(name, err)
	}
	if r == nil {
		return wrap(name, fmt.Errorf("%w: %s reader is nil", ErrParams, field))
	}
	body, contentType := multipartBody(field, filename, r, params)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(path), body)
	if err != nil {
		_ = body.Close()
		return wrap(name, err)
	}
	req.Header.Set("Content-Type", contentType)
	return wrap(name, c.decode(req, out))
}

func multipartBody(field, filename string, r io.Reader, params url.Values) (io.ReadCloser, string) {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		err := writeMultipart(mw, field, filename, r, params)
		cerr := mw.Close()
		if err == nil {
			err = cerr
		}
		_ = pw.CloseWithError(err)
	}()
	return pr, mw.FormDataContentType()
}

func writeMultipart(mw *multipart.Writer, field, filename string, r io.Reader, params url.Values) error {
	for key, vals := range params {
		for _, val := range vals {
			if err := mw.WriteField(key, val); err != nil {
				return err
			}
		}
	}
	part, err := mw.CreateFormFile(field, filename)
	if err != nil {
		return err
	}
	_, err = io.Copy(part, r)
	return err
}

func (c *Client) decode(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseError(resp)
	}
	defer drainAndClose(resp.Body)
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func (c *Client) endpoint(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasSuffix(path, ".json") {
		path += ".json"
	}
	return c.baseURL + path
}
