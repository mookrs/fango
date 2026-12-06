package fanfou

import (
	"net/url"
	"strconv"
)

func formValues(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] != "" {
			v.Set(kv[i], kv[i+1])
		}
	}
	return v
}

func setInt(v url.Values, key string, n int) {
	if n != 0 {
		v.Set(key, strconv.Itoa(n))
	}
}

// TimelineParams are the optional arguments shared by status lists.
type TimelineParams struct {
	ID      string
	SinceID string
	MaxID   string
	Count   int
	Page    int
	Mode    string
	Format  string
}

func (p TimelineParams) values() url.Values {
	v := formValues(
		"id", p.ID,
		"since_id", p.SinceID,
		"max_id", p.MaxID,
		"mode", p.Mode,
		"format", p.Format,
	)
	setInt(v, "count", p.Count)
	setInt(v, "page", p.Page)
	return v
}

// PublicTimelineParams are the optional arguments of the public timeline.
type PublicTimelineParams struct {
	SinceID string
	MaxID   string
	Count   int
	Mode    string
	Format  string
}

func (p PublicTimelineParams) values() url.Values {
	v := formValues(
		"since_id", p.SinceID,
		"max_id", p.MaxID,
		"mode", p.Mode,
		"format", p.Format,
	)
	setInt(v, "count", p.Count)
	return v
}

// ShowParams are the optional arguments of a single-object read.
type ShowParams struct {
	Mode   string
	Format string
}

func (p ShowParams) values() url.Values {
	return formValues("mode", p.Mode, "format", p.Format)
}

// UpdateParams are the optional arguments of statuses/update.
type UpdateParams struct {
	InReplyToStatusID string
	InReplyToUserID   string
	RepostStatusID    string
	Source            string
	Location          string
	Mode              string
	Format            string
}

func (p UpdateParams) values() url.Values {
	return formValues(
		"in_reply_to_status_id", p.InReplyToStatusID,
		"in_reply_to_user_id", p.InReplyToUserID,
		"repost_status_id", p.RepostStatusID,
		"source", p.Source,
		"location", p.Location,
		"mode", p.Mode,
		"format", p.Format,
	)
}

// UserParams addresses a user. An empty ID means the logged-in user.
type UserParams struct {
	ID     string
	Mode   string
	Format string
}

func (p UserParams) values() url.Values {
	return formValues("id", p.ID, "mode", p.Mode, "format", p.Format)
}

// PageParams are count, page, mode, and format.
type PageParams struct {
	Count  int
	Page   int
	Mode   string
	Format string
}

func (p PageParams) values() url.Values {
	v := formValues("mode", p.Mode, "format", p.Format)
	setInt(v, "count", p.Count)
	setInt(v, "page", p.Page)
	return v
}

// IDListParams are the optional arguments of an id list.
type IDListParams struct {
	ID    string
	Count int
	Page  int
}

func (p IDListParams) values() url.Values {
	v := formValues("id", p.ID)
	setInt(v, "count", p.Count)
	setInt(v, "page", p.Page)
	return v
}

// FriendshipParams identifies the two users of friendships/show.
// Each side needs an id or a login name.
type FriendshipParams struct {
	SourceID        string
	SourceLoginName string
	TargetID        string
	TargetLoginName string
}

func (p FriendshipParams) validate() error {
	if p.SourceID == "" && p.SourceLoginName == "" {
		return required("source", "")
	}
	if p.TargetID == "" && p.TargetLoginName == "" {
		return required("target", "")
	}
	return nil
}

func (p FriendshipParams) values() url.Values {
	return formValues(
		"source_id", p.SourceID,
		"source_login_name", p.SourceLoginName,
		"target_id", p.TargetID,
		"target_login_name", p.TargetLoginName,
	)
}

// DirectMessageParams are the optional arguments of a direct-message list.
type DirectMessageParams struct {
	SinceID string
	MaxID   string
	Count   int
	Page    int
	Mode    string
}

func (p DirectMessageParams) values() url.Values {
	v := formValues("since_id", p.SinceID, "max_id", p.MaxID, "mode", p.Mode)
	setInt(v, "count", p.Count)
	setInt(v, "page", p.Page)
	return v
}

// DirectMessageCreateParams are the optional arguments of a new direct message.
type DirectMessageCreateParams struct {
	InReplyToID string
	Mode        string
}

func (p DirectMessageCreateParams) values() url.Values {
	return formValues("in_reply_to_id", p.InReplyToID, "mode", p.Mode)
}

// FavoritesParams are the optional arguments of a favorite write.
type FavoritesParams struct {
	Mode   string
	Format string
}

func (p FavoritesParams) values() url.Values {
	return formValues("mode", p.Mode, "format", p.Format)
}

// UploadParams are the optional arguments of photos/upload.
type UploadParams struct {
	Status   string
	Source   string
	Location string
	Mode     string
	Format   string
}

func (p UploadParams) values() url.Values {
	return formValues(
		"status", p.Status,
		"source", p.Source,
		"location", p.Location,
		"mode", p.Mode,
		"format", p.Format,
	)
}

// ProfileParams are the optional arguments of account/update_profile.
type ProfileParams struct {
	Name        string
	URL         string
	Location    string
	Description string
	Email       string
	Mode        string
}

func (p ProfileParams) values() url.Values {
	return formValues(
		"name", p.Name,
		"url", p.URL,
		"location", p.Location,
		"description", p.Description,
		"email", p.Email,
		"mode", p.Mode,
	)
}

// SearchParams are the optional arguments of a status search.
type SearchParams struct {
	ID      string
	SinceID string
	MaxID   string
	Count   int
	Page    int
	Mode    string
	Format  string
}

func (p SearchParams) values(query string) url.Values {
	v := formValues(
		"q", query,
		"id", p.ID,
		"since_id", p.SinceID,
		"max_id", p.MaxID,
		"mode", p.Mode,
		"format", p.Format,
	)
	setInt(v, "count", p.Count)
	setInt(v, "page", p.Page)
	return v
}
