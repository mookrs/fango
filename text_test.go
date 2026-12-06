package fanfou

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntitiesMention(t *testing.T) {
	entities := Entities(`Hi @<a href="https://fanfou.com/lito">Lito</a>`)
	require.Len(t, entities, 2)
	text, ok := entities[0].(TextEntity)
	require.True(t, ok)
	assert.Equal(t, "Hi ", text.Text)
	mention, ok := entities[1].(MentionEntity)
	require.True(t, ok)
	assert.Equal(t, "@Lito", mention.Text)
	assert.Equal(t, "Lito", mention.Name)
	assert.Equal(t, "lito", mention.ID)
	assert.Equal(t, "Hi @Lito", PlainText(entities))
}

func TestEntitiesTopicAndLink(t *testing.T) {
	entities := Entities(`see #<a href="/q/fanfou">fanfou</a># and <a href="https://example.com">example</a>`)
	require.Len(t, entities, 4)
	topic, ok := entities[1].(TopicEntity)
	require.True(t, ok)
	assert.Equal(t, "#fanfou#", topic.Text)
	assert.Equal(t, "fanfou", topic.Query)
	link, ok := entities[3].(LinkEntity)
	require.True(t, ok)
	assert.Equal(t, "example", link.Text)
	assert.Equal(t, "https://example.com", link.Link)
}

func TestBoldTexts(t *testing.T) {
	assert.True(t, HasBold("Hi <b>Fanfou</b>"))
	assert.Equal(t, "Hi Fanfou", RemoveBoldTag("Hi <b>Fanfou</b>"))
	assert.Equal(t, []BoldText{
		{Text: "Hi ", Bold: false},
		{Text: "Fanfou", Bold: true},
	}, BoldTexts("Hi <b>Fanfou</b>"))
}

func TestStatusKind(t *testing.T) {
	assert.Equal(t, KindReply, Kind(Status{InReplyToUserID: "lito"}))
	assert.Equal(t, KindRepost, Kind(Status{RepostStatusID: "1"}))
	origin := Status{Text: "转@lito hi"}
	assert.Equal(t, KindOrigin, Kind(origin))
	assert.True(t, IsOriginRepost(origin))
	assert.False(t, IsOriginRepost(Status{Text: "hello"}))
}

func TestSourceAnchor(t *testing.T) {
	source := `<a href="https://fanfou.com" target="_blank">Fanfou</a>`
	assert.Equal(t, "Fanfou", SourceName(source))
	assert.Equal(t, "https://fanfou.com", SourceURL(source))
	assert.Equal(t, "网页", SourceName("网页"))
	assert.Empty(t, SourceURL("网页"))
}

func TestEntitiesMentionImmediatelyBeforeTopic(t *testing.T) {
	entities := Entities(`@<a href="https://fanfou.com/lito">Lito</a>#<a href="/q/hi" target="_blank">hi</a>#`)
	require.Len(t, entities, 2)
	mention, ok := entities[0].(MentionEntity)
	require.True(t, ok)
	assert.Equal(t, "@Lito", mention.Text)
	assert.Equal(t, "Lito", mention.Name)
	assert.Equal(t, "lito", mention.ID)

	topic, ok := entities[1].(TopicEntity)
	require.True(t, ok)
	assert.Equal(t, "#hi#", topic.Text)
	assert.Equal(t, "hi", topic.Query)
	assert.Equal(t, "@Lito#hi#", PlainText(entities))
}

func TestEntitiesPrefixedExternalLinksNotDropped(t *testing.T) {
	entities := Entities(`@<a href="https://example.com?a=1&amp;b=2">a &amp; b</a>`)
	require.Len(t, entities, 2)
	text, ok := entities[0].(TextEntity)
	require.True(t, ok)
	assert.Equal(t, "@", text.Text)

	link, ok := entities[1].(LinkEntity)
	require.True(t, ok)
	assert.Equal(t, "a & b", link.Text)
	assert.Equal(t, "https://example.com?a=1&b=2", link.Link)
	assert.Equal(t, "@a & b", PlainText(entities))
}

func TestEntitiesNoDoubleUnescapeAndMentionBoldStripped(t *testing.T) {
	entities := Entities(`&amp;lt;b&amp;gt; @<a href="https://fanfou.com/lito"><b>Lito</b></a>`)
	require.Len(t, entities, 2)
	text, ok := entities[0].(TextEntity)
	require.True(t, ok)
	assert.Equal(t, "&lt;b&gt; ", text.Text)

	mention, ok := entities[1].(MentionEntity)
	require.True(t, ok)
	assert.Equal(t, "@Lito", mention.Text)
	assert.Equal(t, "Lito", mention.Name)
	assert.Equal(t, "&lt;b&gt; @Lito", PlainText(entities))
}
