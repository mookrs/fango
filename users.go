package fanfou

import (
	"context"
	"net/http"
)

// UsersService reads users, follow lists, and user tags.
type UsersService struct{ client *Client }

// Show returns a user. An empty ID means the logged-in user.
func (s *UsersService) Show(ctx context.Context, params UserParams) (*User, error) {
	var out User
	err := s.client.call(ctx, "Users.Show", http.MethodGet, "/users/show", params.values(), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Tagged returns users marked with tag.
func (s *UsersService) Tagged(ctx context.Context, tag string, params PageParams) ([]User, error) {
	if err := required("tag", tag); err != nil {
		return nil, wrap("Users.Tagged", err)
	}
	v := params.values()
	v.Set("tag", tag)
	var out []User
	err := s.client.call(ctx, "Users.Tagged", http.MethodGet, "/users/tagged", v, &out)
	return out, err
}

// TagList returns the tags on the user. An empty id means the logged-in user.
func (s *UsersService) TagList(ctx context.Context, id string) ([]string, error) {
	v := formValues("id", id)
	var out []string
	err := s.client.call(ctx, "Users.TagList", http.MethodGet, "/users/tag_list", v, &out)
	return out, err
}

// Followers returns the paged follower list from /statuses/followers.
func (s *UsersService) Followers(ctx context.Context, params TimelineParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Users.Followers", http.MethodGet, "/statuses/followers", params.values(), &out)
	return out, err
}

// Followings returns the paged following list from /statuses/friends.
func (s *UsersService) Followings(ctx context.Context, params TimelineParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Users.Followings", http.MethodGet, "/statuses/friends", params.values(), &out)
	return out, err
}

// RecentFollowers returns followers who logged in recently, from /users/followers.
func (s *UsersService) RecentFollowers(ctx context.Context, params TimelineParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Users.RecentFollowers", http.MethodGet, "/users/followers", params.values(), &out)
	return out, err
}

// RecentFollowings returns followings who logged in recently, from /users/friends.
func (s *UsersService) RecentFollowings(ctx context.Context, params TimelineParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Users.RecentFollowings", http.MethodGet, "/users/friends", params.values(), &out)
	return out, err
}

// FollowerIDs returns follower ids from /followers/ids.
func (s *UsersService) FollowerIDs(ctx context.Context, params IDListParams) ([]string, error) {
	var out []string
	err := s.client.call(ctx, "Users.FollowerIDs", http.MethodGet, "/followers/ids", params.values(), &out)
	return out, err
}

// FollowingIDs returns following ids from /friends/ids.
func (s *UsersService) FollowingIDs(ctx context.Context, params IDListParams) ([]string, error) {
	var out []string
	err := s.client.call(ctx, "Users.FollowingIDs", http.MethodGet, "/friends/ids", params.values(), &out)
	return out, err
}

// Recommendation returns accounts Fanfou suggests following.
func (s *UsersService) Recommendation(ctx context.Context, params PageParams) ([]User, error) {
	var out []User
	err := s.client.call(ctx, "Users.Recommendation", http.MethodGet, "/users/recommendation", params.values(), &out)
	return out, err
}

// CancelRecommendation dismisses a suggested account.
func (s *UsersService) CancelRecommendation(ctx context.Context, id string, params ShowParams) (*User, error) {
	if err := required("id", id); err != nil {
		return nil, wrap("Users.CancelRecommendation", err)
	}
	v := params.values()
	v.Set("id", id)
	var out User
	err := s.client.call(ctx, "Users.CancelRecommendation", http.MethodPost, "/users/cancel_recommendation", v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
