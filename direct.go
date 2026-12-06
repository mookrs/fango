package fanfou

import (
	"context"
	"net/http"
)

// DirectMessagesService reads and sends private messages.
type DirectMessagesService struct{ client *Client }

// Destroy deletes one private message.
func (s *DirectMessagesService) Destroy(ctx context.Context, id string) (*DirectMessage, error) {
	if err := required("id", id); err != nil {
		return nil, wrap("DirectMessages.Destroy", err)
	}
	var out DirectMessage
	err := s.client.call(ctx, "DirectMessages.Destroy", http.MethodPost, "/direct_messages/destroy", formValues("id", id), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Conversation returns the thread with the user id.
func (s *DirectMessagesService) Conversation(ctx context.Context, id string, params DirectMessageParams) ([]DirectMessage, error) {
	if err := required("id", id); err != nil {
		return nil, wrap("DirectMessages.Conversation", err)
	}
	v := params.values()
	v.Set("id", id)
	var out []DirectMessage
	err := s.client.call(ctx, "DirectMessages.Conversation", http.MethodGet, "/direct_messages/conversation", v, &out)
	return out, err
}

// Create sends a private message. user is an id or login name.
func (s *DirectMessagesService) Create(ctx context.Context, user, text string, params DirectMessageCreateParams) (*DirectMessage, error) {
	if err := required("user", user); err != nil {
		return nil, wrap("DirectMessages.Create", err)
	}
	if err := required("text", text); err != nil {
		return nil, wrap("DirectMessages.Create", err)
	}
	v := params.values()
	v.Set("user", user)
	v.Set("text", text)
	var out DirectMessage
	err := s.client.call(ctx, "DirectMessages.Create", http.MethodPost, "/direct_messages/new", v, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ConversationList returns one row per private-message thread.
func (s *DirectMessagesService) ConversationList(ctx context.Context, params PageParams) ([]Conversation, error) {
	var out []Conversation
	err := s.client.call(ctx, "DirectMessages.ConversationList", http.MethodGet, "/direct_messages/conversation_list", params.values(), &out)
	return out, err
}

// Inbox returns received private messages.
func (s *DirectMessagesService) Inbox(ctx context.Context, params DirectMessageParams) ([]DirectMessage, error) {
	var out []DirectMessage
	err := s.client.call(ctx, "DirectMessages.Inbox", http.MethodGet, "/direct_messages/inbox", params.values(), &out)
	return out, err
}

// Sent returns sent private messages.
func (s *DirectMessagesService) Sent(ctx context.Context, params DirectMessageParams) ([]DirectMessage, error) {
	var out []DirectMessage
	err := s.client.call(ctx, "DirectMessages.Sent", http.MethodGet, "/direct_messages/sent", params.values(), &out)
	return out, err
}
