package fanfou

import (
	"context"
	"net/http"
	"strconv"
)

// SavedSearchesService stores search queries for the logged-in user.
type SavedSearchesService struct{ client *Client }

// Create stores query.
func (s *SavedSearchesService) Create(ctx context.Context, query string) (*SavedSearch, error) {
	if err := required("query", query); err != nil {
		return nil, wrap("SavedSearches.Create", err)
	}
	var out SavedSearch
	err := s.client.call(ctx, "SavedSearches.Create", http.MethodPost, "/saved_searches/create", formValues("query", query), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Destroy deletes the saved search id.
func (s *SavedSearchesService) Destroy(ctx context.Context, id int64) (*SavedSearch, error) {
	return s.byID(ctx, "SavedSearches.Destroy", http.MethodPost, "/saved_searches/destroy", id)
}

// Show returns one saved search.
func (s *SavedSearchesService) Show(ctx context.Context, id int64) (*SavedSearch, error) {
	return s.byID(ctx, "SavedSearches.Show", http.MethodGet, "/saved_searches/show", id)
}

// List returns the logged-in user's saved searches.
func (s *SavedSearchesService) List(ctx context.Context) ([]SavedSearch, error) {
	var out []SavedSearch
	err := s.client.call(ctx, "SavedSearches.List", http.MethodGet, "/saved_searches/list", nil, &out)
	return out, err
}

func (s *SavedSearchesService) byID(ctx context.Context, name, method, path string, id int64) (*SavedSearch, error) {
	if id == 0 {
		return nil, wrap(name, required("id", ""))
	}
	var out SavedSearch
	err := s.client.call(ctx, name, method, path, formValues("id", strconv.FormatInt(id, 10)), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
