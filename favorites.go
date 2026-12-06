package fanfou

import (
	"context"
	"net/http"
	"net/url"
)

// FavoritesService reads and changes favorites.
// The status or user id is part of the path.
type FavoritesService struct{ client *Client }

// List returns favorited statuses. An empty ID lists the logged-in user's favorites.
func (s *FavoritesService) List(ctx context.Context, params TimelineParams) ([]Status, error) {
	path := "/favorites"
	query := params.values()
	if id := query.Get("id"); id != "" {
		path = "/favorites/" + url.PathEscape(id)
		query.Del("id")
	}
	var out []Status
	err := s.client.call(ctx, "Favorites.List", http.MethodGet, path, query, &out)
	return out, err
}

// Create favorites the status id.
func (s *FavoritesService) Create(ctx context.Context, id string, params FavoritesParams) (*Status, error) {
	return s.write(ctx, "Favorites.Create", "/favorites/create/", id, params.values())
}

// Destroy removes the favorite on the status id.
func (s *FavoritesService) Destroy(ctx context.Context, id string, params FavoritesParams) (*Status, error) {
	return s.write(ctx, "Favorites.Destroy", "/favorites/destroy/", id, params.values())
}

func (s *FavoritesService) write(ctx context.Context, name, prefix, id string, params url.Values) (*Status, error) {
	if err := required("id", id); err != nil {
		return nil, wrap(name, err)
	}
	var out Status
	err := s.client.call(ctx, name, http.MethodPost, prefix+url.PathEscape(id), params, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
