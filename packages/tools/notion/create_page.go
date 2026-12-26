package notion

import (
	"context"
	"net/http"
)

// CreatePageRequest defines the payload for Notion POST /v1/pages.
type CreatePageRequest struct {
	Parent     map[string]any `json:"parent"`
	Properties map[string]any `json:"properties"`
	Children   []any          `json:"children,omitempty"`
}

// CreatePageResponse represents the Notion /v1/pages response.
type CreatePageResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// CreatePage creates a new page in Notion.
func (c *Client) CreatePage(ctx context.Context, req CreatePageRequest) (*CreatePageResponse, error) {
	var resp CreatePageResponse
	if err := c.doRequest(ctx, http.MethodPost, "/pages", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
