package fanfou

// Status represents a Fanfou status (post).
type Status struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
	Source    string `json:"source"`
	User      *User  `json:"user"`
}

// User represents a Fanfou user.
type User struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ScreenName  string `json:"screen_name"`
	Description string `json:"description"`
}

// TimelineParams are optional parameters for timeline requests.
// Nil pointer fields are omitted (API default used).
type TimelineParams struct {
	Count   *int    // number of statuses to return
	SinceID *string // return statuses newer than this ID
	MaxID   *string // return statuses older than or equal to this ID
	Page    *int    // page number
}

// UpdateParams are optional parameters for status update requests.
type UpdateParams struct {
	InReplyToID *string  // ID of status being replied to
	Lat         *float64 // latitude; must be set together with Long
	Long        *float64 // longitude; must be set together with Lat
}

// SearchParams are optional parameters for user search requests.
type SearchParams struct {
	Count *int
	Page  *int
}

// PageParams are optional parameters for paginated list requests.
type PageParams struct {
	Count *int
	Page  *int
}
