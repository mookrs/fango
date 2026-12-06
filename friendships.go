package fanfou

import (
	"context"
	"net/http"
	"net/url"
)

// FriendshipsService follows and unfollows users.
type FriendshipsService struct{ client *Client }

// Create follows the user id.
func (s *FriendshipsService) Create(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Friendships.Create", "/friendships/create", id, params.values())
}

// Destroy unfollows the user id.
func (s *FriendshipsService) Destroy(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Friendships.Destroy", "/friendships/destroy", id, params.values())
}

// Requests returns pending follow requests.
func (s *FriendshipsService) Requests(ctx context.Context, params PageParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Friendships.Requests", http.MethodGet, "/friendships/requests", params.values(), &out)
	return out, err
}

// Deny rejects a follow request.
func (s *FriendshipsService) Deny(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Friendships.Deny", "/friendships/deny", id, params.values())
}

// Accept approves a follow request.
func (s *FriendshipsService) Accept(ctx context.Context, id string, params ShowParams) (*User, error) {
	return s.write(ctx, "Friendships.Accept", "/friendships/accept", id, params.values())
}

// Exists reports whether userA follows userB.
func (s *FriendshipsService) Exists(ctx context.Context, userA, userB string) (bool, error) {
	if err := required("user_a", userA); err != nil {
		return false, wrap("Friendships.Exists", err)
	}
	if err := required("user_b", userB); err != nil {
		return false, wrap("Friendships.Exists", err)
	}
	var out bool
	err := s.client.call(ctx, "Friendships.Exists", http.MethodGet, "/friendships/exists", formValues("user_a", userA, "user_b", userB), &out)
	return out, err
}

// Show returns the follow state between two users, in both directions.
func (s *FriendshipsService) Show(ctx context.Context, params FriendshipParams) (*Friendship, error) {
	if err := params.validate(); err != nil {
		return nil, wrap("Friendships.Show", err)
	}
	var out Friendship
	err := s.client.call(ctx, "Friendships.Show", http.MethodGet, "/friendships/show", params.values(), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *FriendshipsService) write(ctx context.Context, name, path, id string, v url.Values) (*User, error) {
	if err := required("id", id); err != nil {
		return nil, wrap(name, err)
	}
	v.Set("id", id)
	var out User
	err := s.client.call(ctx, name, http.MethodPost, path, v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
