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
