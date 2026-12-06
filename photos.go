package fanfou

import (
	"context"
	"io"
	"net/http"
)

// PhotosService reads photo timelines and uploads a photo.
type PhotosService struct{ client *Client }

// UserTimeline returns statuses that contain a photo.
// An empty ID means the logged-in user.
func (s *PhotosService) UserTimeline(ctx context.Context, params TimelineParams) ([]Status, error) {
	var out []Status
	err := s.client.call(ctx, "Photos.UserTimeline", http.MethodGet, "/photos/user_timeline", params.values(), &out)
	return out, err
}

// Upload posts a photo. The multipart field name is photo.
// The file bytes are not part of the OAuth signature.
func (s *PhotosService) Upload(ctx context.Context, r io.Reader, filename string, params UploadParams) (*Status, error) {
	var out Status
	err := s.client.upload(ctx, "Photos.Upload", "/photos/upload", "photo", filename, r, params.values(), &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
