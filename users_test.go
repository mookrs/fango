package fanfou

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsersShow(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/show.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/show.json")
	})
	user, err := client.Users.Show("testuser")
	require.NoError(t, err)
	assert.Equal(t, "user1", user.ID)
	assert.Equal(t, "testuser", user.ScreenName)
}

func TestUsersShowSelf(t *testing.T) {
	// Empty id string should omit the id parameter entirely.
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/show.json")
	})
	_, err := client.Users.Show("")
	require.NoError(t, err)
}

func TestUsersSearch(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/search.json", r.URL.Path)
		assert.Equal(t, "test", r.URL.Query().Get("q"))
		serveFixture(t, w, "testdata/users/search.json")
	})
	users, err := client.Users.Search("test", nil)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUsersFollowers(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/followers.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/followers.json")
	})
	users, err := client.Users.Followers("testuser", nil)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUsersFriends(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users/friends.json", r.URL.Path)
		assert.Equal(t, "testuser", r.URL.Query().Get("id"))
		serveFixture(t, w, "testdata/users/followers.json")
	})
	users, err := client.Users.Friends("testuser", nil)
	require.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestUsersErrorParsing(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		serveError(w, http.StatusNotFound, "user not found")
	})
	_, err := client.Users.Show("ghost")
	require.Error(t, err)
	var notFoundErr *NotFoundError
	assert.True(t, errors.As(err, &notFoundErr))
	assert.Equal(t, "user not found", notFoundErr.Message)
}
