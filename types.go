package fanfou

import (
	"encoding/json"
	"fmt"
	"time"
)

const timestampLayout = "Mon Jan 02 15:04:05 -0700 2006"

// Time is a Fanfou timestamp. The wire format is timestampLayout.
// An empty string decodes as the zero time. Any other unparseable value fails the decode.
type Time struct{ time.Time }

func (t *Time) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	parsed, err := time.Parse(timestampLayout, s)
	if err != nil {
		return fmt.Errorf("fanfou time %q: %w", s, err)
	}
	t.Time = parsed
	return nil
}

func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte(`""`), nil
	}
	return json.Marshal(t.Format(timestampLayout))
}

const (
	ModeDefault = "default"
	ModeLite    = "lite"
	FormatHTML  = "html"
)

// Status is one Fanfou post.
type Status struct {
	CreatedAt           Time    `json:"created_at"`
	ID                  string  `json:"id"`
	RawID               int64   `json:"rawid"`
	Text                string  `json:"text"`
	Source              string  `json:"source"`
	Truncated           bool    `json:"truncated"`
	Favorited           bool    `json:"favorited"`
	IsSelf              bool    `json:"is_self"`
	Location            string  `json:"location"`
	InReplyToStatusID   string  `json:"in_reply_to_status_id"`
	InReplyToUserID     string  `json:"in_reply_to_user_id"`
	InReplyToScreenName string  `json:"in_reply_to_screen_name"`
	InReplyToLastmsgID  string  `json:"in_reply_to_lastmsg_id"`
	RepostStatusID      string  `json:"repost_status_id"`
	RepostStatus        *Status `json:"repost_status"`
	RepostUserID        string  `json:"repost_user_id"`
	RepostScreenName    string  `json:"repost_screen_name"`
	User                *User   `json:"user"`
	Photo               *Photo  `json:"photo"`
}

// User is a Fanfou account.
type User struct {
	ID                        string  `json:"id"`
	Name                      string  `json:"name"`
	ScreenName                string  `json:"screen_name"`
	UniqueID                  string  `json:"unique_id"`
	Location                  string  `json:"location"`
	Gender                    string  `json:"gender"`
	Birthday                  string  `json:"birthday"`
	Description               string  `json:"description"`
	ProfileImageURL           string  `json:"profile_image_url"`
	ProfileImageURLLarge      string  `json:"profile_image_url_large"`
	URL                       string  `json:"url"`
	Protected                 bool    `json:"protected"`
	FollowersCount            int     `json:"followers_count"`
	FriendsCount              int     `json:"friends_count"`
	FavouritesCount           int     `json:"favourites_count"`
	StatusesCount             int     `json:"statuses_count"`
	PhotoCount                int     `json:"photo_count"`
	Following                 bool    `json:"following"`
	Notifications             bool    `json:"notifications"`
	CreatedAt                 Time    `json:"created_at"`
	UTCOffset                 int     `json:"utc_offset"`
	ProfileBackgroundColor    string  `json:"profile_background_color"`
	ProfileTextColor          string  `json:"profile_text_color"`
	ProfileLinkColor          string  `json:"profile_link_color"`
	ProfileSidebarFillColor   string  `json:"profile_sidebar_fill_color"`
	ProfileSidebarBorderColor string  `json:"profile_sidebar_border_color"`
	ProfileBackgroundImageURL string  `json:"profile_background_image_url"`
	ProfileBackgroundTile     bool    `json:"profile_background_tile"`
	Status                    *Status `json:"status"`
}

// Photo is an image attached to a Status.
type Photo struct {
	URL      string `json:"url"`
	ImageURL string `json:"imageurl"`
	ThumbURL string `json:"thumburl"`
	LargeURL string `json:"largeurl"`
}

// DirectMessage is a private message between two users.
type DirectMessage struct {
	ID                  string         `json:"id"`
	Text                string         `json:"text"`
	SenderID            string         `json:"sender_id"`
	RecipientID         string         `json:"recipient_id"`
	CreatedAt           Time           `json:"created_at"`
	SenderScreenName    string         `json:"sender_screen_name"`
	RecipientScreenName string         `json:"recipient_screen_name"`
	Sender              *User          `json:"sender"`
	Recipient           *User          `json:"recipient"`
	InReplyTo           *DirectMessage `json:"in_reply_to"`
}

// Conversation is one private-message thread in the conversation list.
type Conversation struct {
	DM           DirectMessage `json:"dm"`
	OtherID      string        `json:"otherid"`
	MessageCount int           `json:"msg_num"`
	New          bool          `json:"new_conv"`
}

// SavedSearch is a query stored by the logged-in user.
type SavedSearch struct {
	ID        int64  `json:"id"`
	Query     string `json:"query"`
	Name      string `json:"name"`
	CreatedAt Time   `json:"created_at"`
}

// Trend is one current hot topic.
type Trend struct {
	Name  string `json:"name"`
	Query string `json:"query"`
	URL   string `json:"url"`
}

// TrendList is the payload of trends/list.
type TrendList struct {
	AsOf   Time    `json:"as_of"`
	Trends []Trend `json:"trends"`
}

// UserSearch is the payload of search/users.
type UserSearch struct {
	Total int    `json:"total_number"`
	Users []User `json:"users"`
}

// Notification counts unread mentions, direct messages, and follow requests.
type Notification struct {
	Mentions       int `json:"mentions"`
	DirectMessages int `json:"direct_messages"`
	FriendRequests int `json:"friend_requests"`
}

// RateLimit is the logged-in user's hourly API allowance.
type RateLimit struct {
	ResetTime          Time  `json:"reset_time"`
	RemainingHits      int   `json:"remaining_hits"`
	HourlyLimit        int   `json:"hourly_limit"`
	ResetTimeInSeconds int64 `json:"reset_time_in_seconds"`
}

// NotifyNumber is the badge count stored for this application.
type NotifyNumber struct {
	Result    string `json:"result"`
	NotifyNum int    `json:"notify_num"`
}

// RelationshipUser is one side of a Friendship.
// The four flags arrive as the strings "true" and "false".
type RelationshipUser struct {
	ID                   string `json:"id"`
	ScreenName           string `json:"screen_name"`
	Following            bool   `json:"-"`
	FollowedBy           bool   `json:"-"`
	NotificationsEnabled bool   `json:"-"`
	Blocking             bool   `json:"-"`
}

type relationshipUserWire struct {
	ID                   string   `json:"id"`
	ScreenName           string   `json:"screen_name"`
	Following            wireBool `json:"following"`
	FollowedBy           wireBool `json:"followed_by"`
	NotificationsEnabled wireBool `json:"notifications_enabled"`
	Blocking             wireBool `json:"blocking"`
}

func (u *RelationshipUser) UnmarshalJSON(data []byte) error {
	var raw relationshipUserWire
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*u = RelationshipUser{
		ID:                   raw.ID,
		ScreenName:           raw.ScreenName,
		Following:            bool(raw.Following),
		FollowedBy:           bool(raw.FollowedBy),
		NotificationsEnabled: bool(raw.NotificationsEnabled),
		Blocking:             bool(raw.Blocking),
	}
	return nil
}

// Friendship is the follow state between two users, in both directions.
type Friendship struct {
	Source RelationshipUser `json:"source"`
	Target RelationshipUser `json:"target"`
}

type friendshipWire struct {
	Relationship struct {
		Source RelationshipUser `json:"source"`
		Target RelationshipUser `json:"target"`
	} `json:"relationship"`
}

func (f *Friendship) UnmarshalJSON(data []byte) error {
	var raw friendshipWire
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	f.Source = raw.Relationship.Source
	f.Target = raw.Relationship.Target
	return nil
}

// wireBool accepts a JSON bool or the strings "true" and "false".
type wireBool bool

func (b *wireBool) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "true", `"true"`:
		*b = true
		return nil
	case "false", `"false"`, "null", `""`:
		*b = false
		return nil
	default:
		return fmt.Errorf("fanfou bool %s", data)
	}
}
