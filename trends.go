package fanfou

import (
	"context"
	"net/http"
)

// TrendsService reads the current hot topics.
type TrendsService struct{ client *Client }

// List returns the hot topics.
func (s *TrendsService) List(ctx context.Context) (*TrendList, error) {
	var out TrendList
	err := s.client.call(ctx, "Trends.List", http.MethodGet, "/trends/list", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
