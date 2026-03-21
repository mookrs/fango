package fanfou

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// StatusesService provides access to the statuses-related Fanfou API methods.
type StatusesService struct{ client *Client }

// HomeTimeline returns the 20 most recent statuses in the authenticated
// user's home timeline. Pass nil for params to use API defaults.
func (s *StatusesService) HomeTimeline(params *TimelineParams) ([]Status, error) {
	var result []Status
	err := s.client.do(http.MethodGet, "/statuses/home_timeline.json", timelineValues(params), &result)
	return result, err
}

// PublicTimeline returns the 20 most recent public statuses.
func (s *StatusesService) PublicTimeline(params *TimelineParams) ([]Status, error) {
	var result []Status
	err := s.client.do(http.MethodGet, "/statuses/public_timeline.json", timelineValues(params), &result)
	return result, err
}

// UserTimeline returns statuses for the specified user (ID or screen name).
func (s *StatusesService) UserTimeline(id string, params *TimelineParams) ([]Status, error) {
	v := timelineValues(params)
	v.Set("id", id)
	var result []Status
	err := s.client.do(http.MethodGet, "/statuses/user_timeline.json", v, &result)
	return result, err
}

// Show returns a single status by its ID.
func (s *StatusesService) Show(id string) (*Status, error) {
	v := url.Values{"id": {id}}
	var result Status
	if err := s.client.do(http.MethodGet, "/statuses/show.json", v, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update posts a new status. Pass nil for params to use API defaults.
// If params.Lat is set, params.Long must also be set.
func (s *StatusesService) Update(status string, params *UpdateParams) (*Status, error) {
	v := url.Values{"status": {status}}
	if params != nil {
		if params.InReplyToID != nil {
			v.Set("in_reply_to_id", *params.InReplyToID)
		}
		if params.Lat != nil && params.Long != nil {
			v.Set("location", fmt.Sprintf("%f,%f", *params.Lat, *params.Long))
		}
	}
	var result Status
	if err := s.client.do(http.MethodPost, "/statuses/update.json", v, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Destroy deletes the status with the given ID. Returns the deleted status.
func (s *StatusesService) Destroy(id string) (*Status, error) {
	v := url.Values{"id": {id}}
	var result Status
	if err := s.client.do(http.MethodPost, "/statuses/destroy.json", v, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// timelineValues converts TimelineParams into url.Values.
// Nil params returns empty url.Values.
func timelineValues(p *TimelineParams) url.Values {
	v := url.Values{}
	if p == nil {
		return v
	}
	if p.Count != nil {
		v.Set("count", strconv.Itoa(*p.Count))
	}
	if p.SinceID != nil {
		v.Set("since_id", *p.SinceID)
	}
	if p.MaxID != nil {
		v.Set("max_id", *p.MaxID)
	}
	if p.Page != nil {
		v.Set("page", strconv.Itoa(*p.Page))
	}
	return v
}
