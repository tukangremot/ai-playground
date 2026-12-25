package shopee

import (
	"context"
	"net/http"
)

const uploadImagePath = "/api/v2/media_space/upload_image"

// UploadImageRequest defines the request payload for Shopee v2.media_space.upload_image.
type UploadImageRequest struct {
	ImageURL string `json:"image_url"`
	Scene    string `json:"scene,omitempty"`
	Ratio    string `json:"ratio,omitempty"`
}

// UploadImageResponse represents the Shopee v2.media_space.upload_image response.
type UploadImageResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		ImageInfo struct {
			ImageID string `json:"image_id"`
			ImageURL struct {
				ImageURLRegion string `json:"image_url_region"`
				ImageURL       string `json:"image_url"`
			} `json:"image_url_list"`
		} `json:"image_info"`
	} `json:"response"`
}

// UploadImage uploads an image to Shopee Media Space.
func (c *Client) UploadImage(ctx context.Context, req UploadImageRequest) (*UploadImageResponse, error) {
	var resp UploadImageResponse
	if err := c.doRequest(ctx, http.MethodPost, uploadImagePath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
