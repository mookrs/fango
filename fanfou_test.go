package fanfou

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(
		Credentials{Key: "ck", Secret: "cs"},
		Credentials{Key: "at", Secret: "as"},
		WithBaseURL(srv.URL),
	)
}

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

func TestStatusesHomeTimeline(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/statuses/home_timeline.json", r.URL.Path)
		assert.Empty(t, r.URL.Query().Get("count"))
		serveFixture(t, w, "testdata/statuses/home_timeline.json")
	})
	statuses, err := client.Statuses.HomeTimeline(context.Background(), TimelineParams{})
	require.NoError(t, err)
	require.Len(t, statuses, 2)
	assert.Equal(t, "abc123", statuses[0].ID)
	assert.Equal(t, "Hello Fanfou", statuses[0].Text)
	assert.False(t, statuses[0].CreatedAt.IsZero())
}

func TestStatusesHomeTimelineParams(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "5", r.URL.Query().Get("count"))
		assert.Equal(t, "abc", r.URL.Query().Get("since_id"))
		assert.Empty(t, r.URL.Query().Get("page"))
		serveFixture(t, w, "testdata/statuses/home_timeline.json")
	})
	_, err := client.Statuses.HomeTimeline(context.Background(), TimelineParams{Count: 5, SinceID: "abc"})
	require.NoError(t, err)
}

func TestStatusesUpdateAndDestroy(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		require.NoError(t, r.ParseForm())
		switch r.URL.Path {
		case "/statuses/update.json":
			assert.Equal(t, "New post", r.PostFormValue("status"))
			assert.Equal(t, "北京市", r.PostFormValue("location"))
			assert.Empty(t, r.PostFormValue("in_reply_to_status_id"))
			serveFixture(t, w, "testdata/statuses/update.json")
		case "/statuses/destroy.json":
			assert.Equal(t, "abc123", r.PostFormValue("id"))
			serveFixture(t, w, "testdata/statuses/show.json")
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
	})
	status, err := client.Statuses.Update(context.Background(), "New post", UpdateParams{Location: "北京市"})
	require.NoError(t, err)
	assert.Equal(t, "xyz789", status.ID)

	_, err = client.Statuses.Update(context.Background(), "", UpdateParams{})
	require.ErrorIs(t, err, ErrParams)

	deleted, err := client.Statuses.Destroy(context.Background(), "abc123", ShowParams{})
	require.NoError(t, err)
	assert.Equal(t, "abc123", deleted.ID)
}

func TestFollowingsUseStatusesFriends(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/statuses/friends.json", r.URL.Path)
		assert.Equal(t, "lito", r.URL.Query().Get("id"))
		_, _ = w.Write([]byte(`[]`))
	})
	_, err := client.Users.Followings(context.Background(), TimelineParams{ID: "lito"})
	require.NoError(t, err)
}

func TestRecentFollowingsUseUsersFriends(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/friends.json", r.URL.Path)
		_, _ = w.Write([]byte(`[]`))
	})
	_, err := client.Users.RecentFollowings(context.Background(), TimelineParams{})
	require.NoError(t, err)
}

func TestFavoritesIDInPath(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/favorites.json":
			assert.Equal(t, "2", r.URL.Query().Get("page"))
			assert.Empty(t, r.URL.Query().Get("id"))
		case "/favorites/lito.json":
		case "/favorites/create/abc123.json":
			assert.Equal(t, http.MethodPost, r.Method)
			_, _ = w.Write([]byte(`{}`))
			return
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[]`))
	})
	_, err := client.Favorites.List(context.Background(), TimelineParams{Page: 2})
	require.NoError(t, err)
	_, err = client.Favorites.List(context.Background(), TimelineParams{ID: "lito"})
	require.NoError(t, err)
	_, err = client.Favorites.Create(context.Background(), "abc123", FavoritesParams{})
	require.NoError(t, err)
}

func TestFavoriteCreateDecodesObject(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/favorites/create/abc123.json", r.URL.Path)
		serveFixture(t, w, "testdata/statuses/show.json")
	})
	status, err := client.Favorites.Create(context.Background(), "abc123", FavoritesParams{})
	require.NoError(t, err)
	assert.Equal(t, "abc123", status.ID)
}

func TestFriendshipBoolStrings(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "lito", r.URL.Query().Get("source_id"))
		assert.Equal(t, "mookrs", r.URL.Query().Get("target_login_name"))
		_, _ = w.Write([]byte(`{"relationship":{"source":{"id":"lito","screen_name":"Lito","following":"true","followed_by":"false","notifications_enabled":"false","blocking":"true"},"target":{"id":"mookrs","screen_name":"m","following":"false","followed_by":"true"}}}`))
	})
	got, err := client.Friendships.Show(context.Background(), FriendshipParams{SourceID: "lito", TargetLoginName: "mookrs"})
	require.NoError(t, err)
	assert.True(t, got.Source.Following)
	assert.False(t, got.Source.FollowedBy)
	assert.True(t, got.Source.Blocking)
	assert.True(t, got.Target.FollowedBy)

	_, err = client.Friendships.Show(context.Background(), FriendshipParams{SourceID: "lito"})
	require.ErrorIs(t, err, ErrParams)
}

func TestRepostStatusObject(t *testing.T) {
	body := `{"id":"1","text":"x","repost_status_id":"2","repost_status":{"id":"2","text":"origin"}}`
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	})
	status, err := client.Statuses.Show(context.Background(), "1", ShowParams{})
	require.NoError(t, err)
	require.NotNil(t, status.RepostStatus)
	assert.Equal(t, "origin", status.RepostStatus.Text)
	assert.Equal(t, KindRepost, Kind(*status))
}

func TestRepostStatusStringFailsDecode(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"1","repost_status":"转发的消息详情"}`))
	})
	_, err := client.Statuses.Show(context.Background(), "1", ShowParams{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Statuses.Show")
}

func TestAPIErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		target any
	}{
		{"bad request", http.StatusBadRequest, `{"error":"参数错误","request":"/statuses/update.json"}`, new(*BadRequestError)},
		{"auth", http.StatusUnauthorized, `{"error":"auth"}`, new(*AuthError)},
		{"forbidden", http.StatusForbidden, `{"error":"no"}`, new(*ForbiddenError)},
		{"missing", http.StatusNotFound, `{"error":"没有这条消息"}`, new(*NotFoundError)},
		{"other", 500, `{"error":"down"}`, new(*APIError)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})
			_, err := client.Statuses.HomeTimeline(context.Background(), TimelineParams{})
			require.Error(t, err)
			assert.ErrorAs(t, err, tt.target)
		})
	}
}

func TestContextCancel(t *testing.T) {
	started := make(chan struct{})
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	_, err := client.Statuses.HomeTimeline(ctx, TimelineParams{})
	require.Error(t, err)
}

func TestUploadPhotoSkipsFileInFormCheck(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/photos/upload.json", r.URL.Path)
		require.NoError(t, r.ParseMultipartForm(1<<20))
		assert.Equal(t, "hello", r.FormValue("status"))
		file, header, err := r.FormFile("photo")
		require.NoError(t, err)
		defer file.Close()
		assert.Equal(t, "a.jpg", header.Filename)
		got, err := io.ReadAll(file)
		require.NoError(t, err)
		assert.Equal(t, "bytes", string(got))
		serveFixture(t, w, "testdata/statuses/show.json")
	})
	status, err := client.Photos.Upload(context.Background(), strings.NewReader("bytes"), "a.jpg", UploadParams{Status: "hello"})
	require.NoError(t, err)
	assert.Equal(t, "abc123", status.ID)

	_, err = client.Photos.Upload(context.Background(), strings.NewReader("bytes"), "", UploadParams{})
	require.ErrorIs(t, err, ErrParams)
}

func TestNotifyNumberSendsZero(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "0", r.PostFormValue("notify_num"))
		_, _ = w.Write([]byte(`{"result":"ok","notify_num":0}`))
	})
	got, err := client.Account.UpdateNotifyNumber(context.Background(), 0)
	require.NoError(t, err)
	assert.Equal(t, 0, got.NotifyNum)
}

func TestEndpointPaths(t *testing.T) {
	type call struct {
		method string
		path   string
		body   string
		fn     func(*Client) error
	}
	ctx := context.Background()
	calls := []call{
		{http.MethodGet, "/statuses/public_timeline.json", "[]", func(c *Client) error {
			_, err := c.Statuses.PublicTimeline(ctx, PublicTimelineParams{})
			return err
		}},
		{http.MethodGet, "/statuses/user_timeline.json", "[]", func(c *Client) error {
			_, err := c.Statuses.UserTimeline(ctx, TimelineParams{})
			return err
		}},
		{http.MethodGet, "/statuses/replies.json", "[]", func(c *Client) error {
			_, err := c.Statuses.Replies(ctx, TimelineParams{})
			return err
		}},
		{http.MethodGet, "/statuses/mentions.json", "[]", func(c *Client) error {
			_, err := c.Statuses.Mentions(ctx, TimelineParams{})
			return err
		}},
		{http.MethodGet, "/statuses/context_timeline.json", "[]", func(c *Client) error {
			_, err := c.Statuses.ContextTimeline(ctx, "1", ShowParams{})
			return err
		}},
		{http.MethodGet, "/users/show.json", "{}", func(c *Client) error { _, err := c.Users.Show(ctx, UserParams{}); return err }},
		{http.MethodGet, "/users/tagged.json", "[]", func(c *Client) error { _, err := c.Users.Tagged(ctx, "go", PageParams{}); return err }},
		{http.MethodGet, "/users/tag_list.json", "[]", func(c *Client) error { _, err := c.Users.TagList(ctx, ""); return err }},
		{http.MethodGet, "/statuses/followers.json", "[]", func(c *Client) error { _, err := c.Users.Followers(ctx, TimelineParams{}); return err }},
		{http.MethodGet, "/users/followers.json", "[]", func(c *Client) error { _, err := c.Users.RecentFollowers(ctx, TimelineParams{}); return err }},
		{http.MethodGet, "/followers/ids.json", "[]", func(c *Client) error { _, err := c.Users.FollowerIDs(ctx, IDListParams{}); return err }},
		{http.MethodGet, "/friends/ids.json", "[]", func(c *Client) error { _, err := c.Users.FollowingIDs(ctx, IDListParams{}); return err }},
		{http.MethodGet, "/users/recommendation.json", "[]", func(c *Client) error { _, err := c.Users.Recommendation(ctx, PageParams{}); return err }},
		{http.MethodPost, "/users/cancel_recommendation.json", "{}", func(c *Client) error {
			_, err := c.Users.CancelRecommendation(ctx, "lito", ShowParams{})
			return err
		}},
		{http.MethodPost, "/friendships/create.json", "{}", func(c *Client) error { _, err := c.Friendships.Create(ctx, "lito", ShowParams{}); return err }},
		{http.MethodPost, "/friendships/destroy.json", "{}", func(c *Client) error { _, err := c.Friendships.Destroy(ctx, "lito", ShowParams{}); return err }},
		{http.MethodGet, "/friendships/requests.json", "[]", func(c *Client) error { _, err := c.Friendships.Requests(ctx, PageParams{}); return err }},
		{http.MethodPost, "/friendships/deny.json", "{}", func(c *Client) error { _, err := c.Friendships.Deny(ctx, "lito", ShowParams{}); return err }},
		{http.MethodPost, "/friendships/accept.json", "{}", func(c *Client) error { _, err := c.Friendships.Accept(ctx, "lito", ShowParams{}); return err }},
		{http.MethodGet, "/friendships/exists.json", "true", func(c *Client) error { _, err := c.Friendships.Exists(ctx, "a", "b"); return err }},
		{http.MethodPost, "/direct_messages/destroy.json", "{}", func(c *Client) error { _, err := c.DirectMessages.Destroy(ctx, "1"); return err }},
		{http.MethodGet, "/direct_messages/conversation.json", "[]", func(c *Client) error {
			_, err := c.DirectMessages.Conversation(ctx, "lito", DirectMessageParams{})
			return err
		}},
		{http.MethodPost, "/direct_messages/new.json", "{}", func(c *Client) error {
			_, err := c.DirectMessages.Create(ctx, "lito", "hi", DirectMessageCreateParams{})
			return err
		}},
		{http.MethodGet, "/direct_messages/conversation_list.json", "[]", func(c *Client) error {
			_, err := c.DirectMessages.ConversationList(ctx, PageParams{})
			return err
		}},
		{http.MethodGet, "/direct_messages/inbox.json", "[]", func(c *Client) error { _, err := c.DirectMessages.Inbox(ctx, DirectMessageParams{}); return err }},
		{http.MethodGet, "/direct_messages/sent.json", "[]", func(c *Client) error { _, err := c.DirectMessages.Sent(ctx, DirectMessageParams{}); return err }},
		{http.MethodPost, "/favorites/destroy/abc.json", "{}", func(c *Client) error { _, err := c.Favorites.Destroy(ctx, "abc", FavoritesParams{}); return err }},
		{http.MethodGet, "/photos/user_timeline.json", "[]", func(c *Client) error { _, err := c.Photos.UserTimeline(ctx, TimelineParams{}); return err }},
		{http.MethodGet, "/account/verify_credentials.json", "{}", func(c *Client) error { _, err := c.Account.VerifyCredentials(ctx, ShowParams{}); return err }},
		{http.MethodGet, "/account/rate_limit_status.json", "{}", func(c *Client) error { _, err := c.Account.RateLimitStatus(ctx); return err }},
		{http.MethodPost, "/account/update_profile.json", "{}", func(c *Client) error {
			_, err := c.Account.UpdateProfile(ctx, ProfileParams{Name: "n"})
			return err
		}},
		{http.MethodGet, "/account/notification.json", "{}", func(c *Client) error { _, err := c.Account.Notification(ctx); return err }},
		{http.MethodGet, "/account/notify_num.json", `{"result":"ok","notify_num":1}`, func(c *Client) error { _, err := c.Account.NotifyNumber(ctx); return err }},
		{http.MethodGet, "/blocks/ids.json", "[]", func(c *Client) error { _, err := c.Blocks.IDs(ctx); return err }},
		{http.MethodGet, "/blocks/blocking.json", "[]", func(c *Client) error { _, err := c.Blocks.Blocking(ctx, PageParams{}); return err }},
		{http.MethodPost, "/blocks/create.json", "{}", func(c *Client) error { _, err := c.Blocks.Create(ctx, "lito", ShowParams{}); return err }},
		{http.MethodGet, "/blocks/exists.json", "{}", func(c *Client) error { _, err := c.Blocks.Exists(ctx, "lito", ShowParams{}); return err }},
		{http.MethodPost, "/blocks/destroy.json", "{}", func(c *Client) error { _, err := c.Blocks.Destroy(ctx, "lito", ShowParams{}); return err }},
		{http.MethodPost, "/saved_searches/create.json", "{}", func(c *Client) error { _, err := c.SavedSearches.Create(ctx, "fanfou"); return err }},
		{http.MethodPost, "/saved_searches/destroy.json", "{}", func(c *Client) error { _, err := c.SavedSearches.Destroy(ctx, 7); return err }},
		{http.MethodGet, "/saved_searches/show.json", "{}", func(c *Client) error { _, err := c.SavedSearches.Show(ctx, 7); return err }},
		{http.MethodGet, "/saved_searches/list.json", "[]", func(c *Client) error { _, err := c.SavedSearches.List(ctx); return err }},
		{http.MethodGet, "/search/public_timeline.json", "[]", func(c *Client) error {
			_, err := c.Search.PublicTimeline(ctx, "fanfou", SearchParams{})
			return err
		}},
		{http.MethodGet, "/search/user_timeline.json", "[]", func(c *Client) error {
			_, err := c.Search.UserTimeline(ctx, "fanfou", SearchParams{})
			return err
		}},
		{http.MethodGet, "/search/users.json", `{"total_number":0,"users":[]}`, func(c *Client) error {
			_, err := c.Search.Users(ctx, "fanfou", PageParams{})
			return err
		}},
		{http.MethodGet, "/trends/list.json", `{"trends":[]}`, func(c *Client) error { _, err := c.Trends.List(ctx); return err }},
	}
	for _, tt := range calls {
		t.Run(tt.path, func(t *testing.T) {
			var gotMethod, gotPath string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			})
			require.NoError(t, tt.fn(client))
			assert.Equal(t, tt.method, gotMethod)
			assert.Equal(t, tt.path, gotPath)
		})
	}
}

func TestClientGetAppendsJSON(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/account/notification.json", r.URL.Path)
		assert.Equal(t, "1", r.URL.Query().Get("page"))
		_, _ = w.Write([]byte(`{"mentions":2,"direct_messages":0,"friend_requests":1}`))
	})
	var note Notification
	err := client.Get(context.Background(), "/account/notification", formValues("page", "1"), &note)
	require.NoError(t, err)
	assert.Equal(t, 2, note.Mentions)
	assert.Equal(t, 1, note.FriendRequests)
}

func TestAuthTokenFlow(t *testing.T) {
	var gotPath, gotVerifier, gotAuth string
	var gotUser, gotPass string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotVerifier = r.URL.Query().Get("oauth_verifier")
		if r.Method == http.MethodPost {
			require.NoError(t, r.ParseForm())
			gotUser = r.PostFormValue("x_auth_username")
			gotPass = r.PostFormValue("x_auth_password")
		}
		_, _ = w.Write([]byte("oauth_token=tk&oauth_token_secret=ts"))
	}))
	t.Cleanup(srv.Close)

	auth := NewAuth(Credentials{Key: "ck", Secret: "cs"}, WithOAuthBaseURL(srv.URL))
	token, err := auth.RequestToken(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "/oauth/request_token", gotPath)
	assert.NotContains(t, gotAuth, "oauth_token=")
	assert.Equal(t, Credentials{Key: "tk", Secret: "ts"}, token)

	_, err = auth.AccessToken(context.Background(), token, "1234")
	require.NoError(t, err)
	assert.Equal(t, "/oauth/access_token", gotPath)
	assert.Equal(t, "1234", gotVerifier)
	assert.Contains(t, gotAuth, `oauth_token="tk"`)

	_, err = auth.XAuth(context.Background(), "name", "secret")
	require.NoError(t, err)
	assert.Equal(t, "name", gotUser)
	assert.Equal(t, "secret", gotPass)

	assert.Equal(t, srv.URL+"/oauth/authorize?oauth_callback=oob&oauth_token=tk", auth.AuthorizeURL(token, "oob"))
	assert.True(t, strings.HasPrefix(auth.MobileAuthorizeURL(token, "oob"), "https://m.fanfou.com/oauth/authorize?"))

	client := auth.Client(token, WithBaseURL(srv.URL))
	require.NotNil(t, client.Statuses)
}

func TestTimeAndBadTime(t *testing.T) {
	var got Time
	require.NoError(t, got.UnmarshalJSON([]byte(`"Wed Nov 09 07:15:21 +0000 2011"`)))
	assert.Equal(t, 2011, got.Year())
	assert.Equal(t, time.November, got.Month())

	var zero Time
	require.NoError(t, zero.UnmarshalJSON([]byte(`""`)))
	assert.True(t, zero.IsZero())

	var bad Time
	require.Error(t, bad.UnmarshalJSON([]byte(`"yesterday"`)))
}

func TestErrorIsParams(t *testing.T) {
	assert.True(t, errors.Is(wrap("Statuses.Show", required("id", "")), ErrParams))
}

func TestAuthAccessTokenValidation(t *testing.T) {
	auth := NewAuth(Credentials{Key: "ck", Secret: "cs"})
	_, err := auth.AccessToken(context.Background(), Credentials{Secret: "rs"}, "1234")
	require.ErrorIs(t, err, ErrParams)

	_, err = auth.AccessToken(context.Background(), Credentials{Key: "rk"}, "1234")
	require.ErrorIs(t, err, ErrParams)
}

func TestAuthErrorsAreTyped(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string
		target any
	}{
		{"plain 401", http.StatusUnauthorized, "Invalid username or password\n", "Invalid username or password", new(*AuthError)},
		{"json 400", http.StatusBadRequest, `{"error":"bad verifier","request":"/oauth/access_token"}`, "bad verifier", new(*BadRequestError)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			auth := NewAuth(Credentials{Key: "ck", Secret: "cs"}, WithOAuthBaseURL(srv.URL))
			_, err := auth.XAuth(context.Background(), "user", "pass")
			require.Error(t, err)
			assert.ErrorAs(t, err, tt.target)

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.status, apiErr.HTTP)
			assert.Equal(t, tt.want, apiErr.Message)
		})
	}
}

type trackingReadCloser struct {
	r       io.Reader
	drained bool
	closed  bool
}

func (tr *trackingReadCloser) Read(p []byte) (int, error) {
	n, err := tr.r.Read(p)
	if err == io.EOF {
		tr.drained = true
	}
	return n, err
}

func (tr *trackingReadCloser) Close() error {
	tr.closed = true
	return nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDecodeDrainsBodyWhenOutIsNil(t *testing.T) {
	body := &trackingReadCloser{r: strings.NewReader(`{"ok":true}`)}
	hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       body,
			Header:     make(http.Header),
		}, nil
	})}
	client := New(
		Credentials{Key: "ck", Secret: "cs"},
		Credentials{Key: "at", Secret: "as"},
		WithHTTPClient(hc),
	)
	require.NoError(t, client.Get(context.Background(), "/help/test", nil, nil))
	assert.True(t, body.drained)
	assert.True(t, body.closed)
}
