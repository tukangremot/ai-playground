package notion

import (
	"context"
	"net/http"
)

// SearchRequest defines parameters for Notion POST /v1/search.
type SearchRequest struct {
	Query    string `json:"query,omitempty"`
	PageSize int    `json:"page_size,omitempty"`
}

// SearchResultItem represents a page or database returned by Notion search.
type SearchResultItem struct {
	Object string `json:"object"`
	ID     string `json:"id"`
	URL    string `json:"url"`
}

// SearchResponse represents the Notion /v1/search response.
type SearchResponse struct {
	Results []SearchResultItem `json:"results"`
	HasMore bool               `json:"has_more"`
}

// Search searches Notion pages and databases accessible to the integration.
func (c *Client) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	var resp SearchResponse
	if err := c.doRequest(ctx, http.MethodPost, "/search", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
