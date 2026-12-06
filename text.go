package fanfou

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

// StatusKind is reply, repost, or origin.
type StatusKind string

const (
	KindReply  StatusKind = "reply"
	KindRepost StatusKind = "repost"
	KindOrigin StatusKind = "origin"
)

// Entity is one piece of status text. Callers type-switch the concrete types.
type Entity interface{ isEntity() }

// BoldText is a slice of text, with Bold set when Fanfou wrapped it in <b>.
type BoldText struct {
	Text string
	Bold bool
}

// TextEntity is plain text.
type TextEntity struct {
	Text string
	Bold []BoldText
}

func (TextEntity) isEntity() {}

// MentionEntity is an @ in the status text.
type MentionEntity struct {
	Text string
	Name string
	ID   string
	Bold []BoldText
}

func (MentionEntity) isEntity() {}

// TopicEntity is a #topic# in the status text.
type TopicEntity struct {
	Text  string
	Query string
	Bold  []BoldText
}

func (TopicEntity) isEntity() {}

// LinkEntity is a URL in the status text.
type LinkEntity struct {
	Text string
	Link string
	Bold []BoldText
}

func (LinkEntity) isEntity() {}

var (
	topicPattern   = regexp.MustCompile(`#<a href="/q/(?P<link>[^"]*)"[^>]*>(?P<topic>[\s\S]*?)</a>#`)
	mentionPattern = regexp.MustCompile(`@<a href="https?://[\d\-.a-z]*fanfou\.com/(?P<id>[^"]*)"[^>]*>(?P<name>[\s\S]*?)</a>`)
	linkPattern    = regexp.MustCompile(`<a href="(?P<link>[^"]*)"[^>]*>(?P<text>[\s\S]*?)</a>`)
	anchorPattern  = regexp.MustCompile(
		`#<a href="/q/[^"]*"[^>]*>[\s\S]*?</a>#` +
			`|@<a href="https?://[\d\-.a-z]*fanfou\.com/[^"]*"[^>]*>[\s\S]*?</a>` +
			`|<a href="[^"]*"[^>]*>[\s\S]*?</a>`,
	)
	boldPattern   = regexp.MustCompile(`(?s)<b>.*?</b>`)
	boldInner     = regexp.MustCompile(`(?s)<b>(?P<t>.*?)</b>`)
	sourcePattern = regexp.MustCompile(`<a href="(?P<link>.*)" target="_blank">(?P<name>.+)</a>`)
)

// IsReply reports whether the status records a reply.
func IsReply(status Status) bool {
	return status.InReplyToStatusID != "" || status.InReplyToUserID != ""
}

// IsRepost reports whether the status has a Fanfou repost record.
func IsRepost(status Status) bool {
	return status.RepostStatusID != ""
}

// IsOrigin reports whether the status is neither a reply nor a repost.
func IsOrigin(status Status) bool {
	return !IsReply(status) && !IsRepost(status)
}

// IsOriginRepost reports whether an origin status contains the "转@" convention.
func IsOriginRepost(status Status) bool {
	return IsOrigin(status) && strings.Contains(status.Text, "转@")
}

// Kind classifies a status as a reply, a repost, or an origin.
func Kind(status Status) StatusKind {
	if IsReply(status) {
		return KindReply
	}
	if IsRepost(status) {
		return KindRepost
	}
	return KindOrigin
}

// Entities splits HTML status text into text, mentions, topics, and links.
// Status.Text is left unchanged. Pass text fetched with FormatHTML.
func Entities(statusText string) []Entity {
	locs := anchorPattern.FindAllStringIndex(statusText, -1)
	if len(locs) == 0 {
		return []Entity{textEntity(statusText)}
	}
	out := make([]Entity, 0, len(locs)*2+1)
	pos := 0
	for _, loc := range locs {
		if loc[0] > pos {
			out = append(out, textEntity(statusText[pos:loc[0]]))
		}
		item := statusText[loc[0]:loc[1]]
		if entity, ok := anchorEntity(item); ok {
			out = append(out, entity)
		} else {
			out = append(out, textEntity(item))
		}
		pos = loc[1]
	}
	if pos < len(statusText) {
		out = append(out, textEntity(statusText[pos:]))
	}
	return out
}

// PlainText joins entity text into a single plain string.
func PlainText(entities []Entity) string {
	var b strings.Builder
	for _, entity := range entities {
		b.WriteString(entityText(entity))
	}
	return b.String()
}

// HasBold reports whether text contains a <b> element.
func HasBold(text string) bool {
	return boldPattern.MatchString(text)
}

// RemoveBoldTag strips <b> and </b>.
func RemoveBoldTag(text string) string {
	text = strings.ReplaceAll(text, "<b>", "")
	return strings.ReplaceAll(text, "</b>", "")
}

// BoldTexts splits text into bold and plain parts.
func BoldTexts(text string) []BoldText {
	matches := boldPattern.FindAllString(text, -1)
	if matches == nil {
		return []BoldText{{Text: html.UnescapeString(text), Bold: false}}
	}
	out := make([]BoldText, 0, len(matches)*2)
	rest := text
	for _, item := range matches {
		idx := strings.Index(rest, item)
		if idx < 0 {
			continue
		}
		if idx > 0 {
			out = append(out, BoldText{Text: html.UnescapeString(rest[:idx]), Bold: false})
		}
		inner := item
		if parts := boldInner.FindStringSubmatch(item); parts != nil {
			inner = parts[boldInner.SubexpIndex("t")]
		}
		out = append(out, BoldText{Text: html.UnescapeString(inner), Bold: true})
		rest = rest[idx+len(item):]
	}
	if rest != "" {
		out = append(out, BoldText{Text: html.UnescapeString(rest), Bold: false})
	}
	return out
}

// SourceURL returns the href from a status source anchor, or "" when source is plain text.
func SourceURL(source string) string {
	parts := sourcePattern.FindStringSubmatch(source)
	if parts == nil {
		return ""
	}
	return parts[sourcePattern.SubexpIndex("link")]
}

// SourceName returns the visible name from a status source anchor.
// Plain text is returned unchanged.
func SourceName(source string) string {
	parts := sourcePattern.FindStringSubmatch(source)
	if parts == nil {
		return source
	}
	return parts[sourcePattern.SubexpIndex("name")]
}

func textEntity(raw string) TextEntity {
	entity := TextEntity{Text: html.UnescapeString(RemoveBoldTag(raw))}
	if HasBold(raw) {
		entity.Bold = BoldTexts(raw)
	}
	return entity
}

func anchorEntity(item string) (Entity, bool) {
	switch {
	case strings.HasPrefix(item, "#") && topicPattern.MatchString(item):
		parts := topicPattern.FindStringSubmatch(item)
		topic := parts[topicPattern.SubexpIndex("topic")]
		text := ""
		if topic != "" {
			text = "#" + topic + "#"
		}
		rawLink := html.UnescapeString(parts[topicPattern.SubexpIndex("link")])
		query, err := url.PathUnescape(rawLink)
		if err != nil {
			query = rawLink
		}
		entity := TopicEntity{Text: html.UnescapeString(RemoveBoldTag(text)), Query: query}
		if HasBold(text) {
			entity.Bold = BoldTexts(text)
		}
		return entity, true
	case strings.HasPrefix(item, "@") && mentionPattern.MatchString(item):
		parts := mentionPattern.FindStringSubmatch(item)
		name := parts[mentionPattern.SubexpIndex("name")]
		text := ""
		if name != "" {
			text = "@" + name
		}
		entity := MentionEntity{
			Text: html.UnescapeString(RemoveBoldTag(text)),
			Name: html.UnescapeString(RemoveBoldTag(name)),
			ID:   html.UnescapeString(parts[mentionPattern.SubexpIndex("id")]),
		}
		if HasBold(text) {
			entity.Bold = BoldTexts(text)
		}
		return entity, true
	case strings.HasPrefix(item, "<") && linkPattern.MatchString(item):
		parts := linkPattern.FindStringSubmatch(item)
		text := parts[linkPattern.SubexpIndex("text")]
		entity := LinkEntity{
			Text: html.UnescapeString(RemoveBoldTag(text)),
			Link: html.UnescapeString(parts[linkPattern.SubexpIndex("link")]),
		}
		if HasBold(text) {
			entity.Bold = BoldTexts(text)
		}
		return entity, true
	default:
		return nil, false
	}
}

func entityText(entity Entity) string {
	switch entity := entity.(type) {
	case TextEntity:
		return entity.Text
	case MentionEntity:
		return entity.Text
	case TopicEntity:
		return entity.Text
	case LinkEntity:
		return entity.Text
	default:
		return ""
	}
}
