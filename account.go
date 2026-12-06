package fanfou

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// AccountService reads and updates the logged-in account.
type AccountService struct{ client *Client }

// VerifyCredentials returns the logged-in user.
func (s *AccountService) VerifyCredentials(ctx context.Context, params ShowParams) (*User, error) {
	var out User
	err := s.client.call(ctx, "Account.VerifyCredentials", http.MethodGet, "/account/verify_credentials", params.values(), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateProfileImage replaces the account photo. The multipart field name is image.
func (s *AccountService) UpdateProfileImage(ctx context.Context, r io.Reader, filename string, params ShowParams) (*User, error) {
	var out User
	err := s.client.upload(ctx, "Account.UpdateProfileImage", "/account/update_profile_image", "image", filename, r, params.values(), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// RateLimitStatus returns the remaining calls for this hour.
func (s *AccountService) RateLimitStatus(ctx context.Context) (*RateLimit, error) {
	var out RateLimit
	err := s.client.call(ctx, "Account.RateLimitStatus", http.MethodGet, "/account/rate_limit_status", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateProfile changes the profile fields that are set.
func (s *AccountService) UpdateProfile(ctx context.Context, params ProfileParams) (*User, error) {
	var out User
	err := s.client.call(ctx, "Account.UpdateProfile", http.MethodPost, "/account/update_profile", params.values(), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Notification returns unread mentions, direct messages, and follow requests.
func (s *AccountService) Notification(ctx context.Context) (*Notification, error) {
	var out Notification
	err := s.client.call(ctx, "Account.Notification", http.MethodGet, "/account/notification", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateNotifyNumber stores the badge count shown next to this application.
// Zero is sent as zero.
func (s *AccountService) UpdateNotifyNumber(ctx context.Context, n int) (*NotifyNumber, error) {
	var out NotifyNumber
	err := s.client.call(ctx, "Account.UpdateNotifyNumber", http.MethodPost, "/account/update_notify_num", url.Values{
		"notify_num": {strconv.Itoa(n)},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// NotifyNumber returns the badge count stored for this application.
func (s *AccountService) NotifyNumber(ctx context.Context) (*NotifyNumber, error) {
	var out NotifyNumber
	err := s.client.call(ctx, "Account.NotifyNumber", http.MethodGet, "/account/notify_num", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
