package fanfou

import (
	"context"
	"net/http"
)

// StatusesService reads and writes statuses.
type StatusesService struct{ client *Client }

// HomeTimeline returns statuses from the user and the users they follow.
// An empty ID in params means the logged-in user.
func (s *StatusesService) HomeTimeline(ctx context.Context, params TimelineParams) ([]Status, error) {
	var out []Status
	err := s.client.call(ctx, "Statuses.HomeTimeline", http.MethodGet, "/statuses/home_timeline", params.values(), &out)
	return out, err
}

// PublicTimeline returns recent public statuses.
func (s *StatusesService) PublicTimeline(ctx context.Context, params PublicTimelineParams) ([]Status, error) {
	var out []Status
	err := s.client.call(ctx, "Statuses.PublicTimeline", http.MethodGet, "/statuses/public_timeline", params.values(), &out)
	return out, err
}

// UserTimeline returns statuses written by the user in params.ID.
// An empty ID means the logged-in user.
func (s *StatusesService) UserTimeline(ctx context.Context, params TimelineParams) ([]Status, error) {
	var out []Status
	err := s.client.call(ctx, "Statuses.UserTimeline", http.MethodGet, "/statuses/user_timeline", params.values(), &out)
	return out, err
}

// Replies returns statuses that reply to the logged-in user.
func (s *StatusesService) Replies(ctx context.Context, params TimelineParams) ([]Status, error) {
	var out []Status
	err := s.client.call(ctx, "Statuses.Replies", http.MethodGet, "/statuses/replies", params.values(), &out)
	return out, err
}

// Mentions returns statuses that mention the logged-in user.
func (s *StatusesService) Mentions(ctx context.Context, params TimelineParams) ([]Status, error) {
	var out []Status
	err := s.client.call(ctx, "Statuses.Mentions", http.MethodGet, "/statuses/mentions", params.values(), &out)
	return out, err
}

// ContextTimeline returns the conversation around the status id.
func (s *StatusesService) ContextTimeline(ctx context.Context, id string, params ShowParams) ([]Status, error) {
	if err := required("id", id); err != nil {
		return nil, wrap("Statuses.ContextTimeline", err)
	}
	v := params.values()
	v.Set("id", id)
	var out []Status
	err := s.client.call(ctx, "Statuses.ContextTimeline", http.MethodGet, "/statuses/context_timeline", v, &out)
	return out, err
}

// Show returns one status.
func (s *StatusesService) Show(ctx context.Context, id string, params ShowParams) (*Status, error) {
	if err := required("id", id); err != nil {
		return nil, wrap("Statuses.Show", err)
	}
	v := params.values()
	v.Set("id", id)
	var out Status
	err := s.client.call(ctx, "Statuses.Show", http.MethodGet, "/statuses/show", v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update posts a status. location is a place name or "latitude,longitude".
func (s *StatusesService) Update(ctx context.Context, text string, params UpdateParams) (*Status, error) {
	if err := required("status", text); err != nil {
		return nil, wrap("Statuses.Update", err)
	}
	v := params.values()
	v.Set("status", text)
	var out Status
	err := s.client.call(ctx, "Statuses.Update", http.MethodPost, "/statuses/update", v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Destroy deletes the status and returns it.
func (s *StatusesService) Destroy(ctx context.Context, id string, params ShowParams) (*Status, error) {
	if err := required("id", id); err != nil {
		return nil, wrap("Statuses.Destroy", err)
	}
	v := params.values()
	v.Set("id", id)
	var out Status
	err := s.client.call(ctx, "Statuses.Destroy", http.MethodPost, "/statuses/destroy", v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
