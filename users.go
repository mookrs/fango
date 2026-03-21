package fanfou

import (
	"net/http"
	"net/url"
	"strconv"
)

// UsersService provides access to the user-related Fanfou API methods.
type UsersService struct{ client *Client }

// Show returns the user with the given ID or screen name.
// Pass an empty string to return the authenticated user.
func (u *UsersService) Show(id string) (*User, error) {
	v := url.Values{}
	if id != "" {
		v.Set("id", id)
	}
	var result User
	if err := u.client.do(http.MethodGet, "/users/show.json", v, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Search returns users matching the query string.
func (u *UsersService) Search(query string, params *SearchParams) ([]User, error) {
	v := url.Values{"q": {query}}
	if params != nil {
		if params.Count != nil {
			v.Set("count", strconv.Itoa(*params.Count))
		}
		if params.Page != nil {
			v.Set("page", strconv.Itoa(*params.Page))
		}
	}
	var result []User
	err := u.client.do(http.MethodGet, "/users/search.json", v, &result)
	return result, err
}

// Followers returns the followers of the specified user (ID or screen name).
func (u *UsersService) Followers(id string, params *PageParams) ([]User, error) {
	v := pageValues(params)
	v.Set("id", id)
	var result []User
	err := u.client.do(http.MethodGet, "/users/followers.json", v, &result)
	return result, err
}

// Friends returns the accounts the specified user (ID or screen name) follows.
func (u *UsersService) Friends(id string, params *PageParams) ([]User, error) {
	v := pageValues(params)
	v.Set("id", id)
	var result []User
	err := u.client.do(http.MethodGet, "/users/friends.json", v, &result)
	return result, err
}

// pageValues converts PageParams into url.Values.
func pageValues(p *PageParams) url.Values {
	v := url.Values{}
	if p == nil {
		return v
	}
	if p.Count != nil {
		v.Set("count", strconv.Itoa(*p.Count))
	}
	if p.Page != nil {
		v.Set("page", strconv.Itoa(*p.Page))
	}
	return v
}
