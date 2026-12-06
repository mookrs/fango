package fanfou

import (
	"context"
	"net/http"
)

// SearchService searches public statuses, one user's statuses, and users.
type SearchService struct{ client *Client }

// PublicTimeline searches public statuses.
func (s *SearchService) PublicTimeline(ctx context.Context, query string, params SearchParams) ([]Status, error) {
	if err := required("q", query); err != nil {
		return nil, wrap("Search.PublicTimeline", err)
	}
	var out []Status
	err := s.client.call(ctx, "Search.PublicTimeline", http.MethodGet, "/search/public_timeline", params.values(query), &out)
	return out, err
}

// UserTimeline searches one user's statuses. An empty ID searches the logged-in user.
func (s *SearchService) UserTimeline(ctx context.Context, query string, params SearchParams) ([]Status, error) {
	if err := required("q", query); err != nil {
		return nil, wrap("Search.UserTimeline", err)
	}
	var out []Status
	err := s.client.call(ctx, "Search.UserTimeline", http.MethodGet, "/search/user_timeline", params.values(query), &out)
	return out, err
}

// Users searches accounts.
func (s *SearchService) Users(ctx context.Context, query string, params PageParams) (*UserSearch, error) {
	if err := required("q", query); err != nil {
		return nil, wrap("Search.Users", err)
	}
	v := params.values()
	v.Set("q", query)
	var out UserSearch
	err := s.client.call(ctx, "Search.Users", http.MethodGet, "/search/users", v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
