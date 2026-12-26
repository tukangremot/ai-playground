package notion

import (
	"context"
	"fmt"
	"net/http"
)

// QueryDatabaseRequest defines parameters for Notion POST /v1/databases/{id}/query.
type QueryDatabaseRequest struct {
	DatabaseID string         `json:"database_id"`
	Filter     map[string]any `json:"filter,omitempty"`
	PageSize   int            `json:"page_size,omitempty"`
}

// QueryDatabaseResponse represents the Notion database query response.
type QueryDatabaseResponse struct {
	Results []map[string]any `json:"results"`
	HasMore bool             `json:"has_more"`
}

// QueryDatabase queries rows from a Notion database.
func (c *Client) QueryDatabase(ctx context.Context, req QueryDatabaseRequest) (*QueryDatabaseResponse, error) {
	path := fmt.Sprintf("/databases/%s/query", req.DatabaseID)
	body := map[string]any{}
	if req.Filter != nil {
		body["filter"] = req.Filter
	}
	if req.PageSize > 0 {
		body["page_size"] = req.PageSize
	}

	var resp QueryDatabaseResponse
	if err := c.doRequest(ctx, http.MethodPost, path, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
