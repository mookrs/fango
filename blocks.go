package fanfou

import (
	"context"
	"net/http"
	"net/url"
)

// BlocksService reads and edits the block list.
type BlocksService struct{ client *Client }

// IDs returns the blocked account ids.
func (s *BlocksService) IDs(ctx context.Context) ([]string, error) {
	var out []string
	err := s.client.call(ctx, "Blocks.IDs", http.MethodGet, "/blocks/ids", nil, &out)
	return out, err
}

// Blocking returns the blocked accounts.
func (s *BlocksService) Blocking(ctx context.Context, params PageParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Blocks.Blocking", http.MethodGet, "/blocks/blocking", params.values(), &out)
	return out, err
}

// Create blocks the user id.
func (s *BlocksService) Create(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Blocks.Create", http.MethodPost, "/blocks/create", id, params.values())
}

// Exists returns the user when they are blocked.
func (s *BlocksService) Exists(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Blocks.Exists", http.MethodGet, "/blocks/exists", id, params.values())
}

// Destroy removes the user id from the block list.
func (s *BlocksService) Destroy(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Blocks.Destroy", http.MethodPost, "/blocks/destroy", id, params.values())
}

func (s *BlocksService) write(ctx context.Context, name, method, path, id string, v url.Values) (*User, error) {
	if err := required("id", id); err != nil {
		return nil, wrap(name, err)
	}
	v.Set("id", id)
	var out User
	err := s.client.call(ctx, name, method, path, v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
