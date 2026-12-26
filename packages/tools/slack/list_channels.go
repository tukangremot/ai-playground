package slack

import (
	"context"
	"fmt"
	"net/http"
)

// ListChannelsRequest defines parameters for Slack conversations.list.
type ListChannelsRequest struct {
	Types string `json:"types,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// Channel represents a Slack channel summary.
type Channel struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	IsPrivate  bool   `json:"is_private"`
	NumMembers int    `json:"num_members"`
}

// ListChannelsResponse represents the Slack conversations.list response.
type ListChannelsResponse struct {
	OK       bool      `json:"ok"`
	Channels []Channel `json:"channels"`
	Error    string    `json:"error,omitempty"`
}

// ListChannels lists public/private Slack channels.
func (c *Client) ListChannels(ctx context.Context, req ListChannelsRequest) (*ListChannelsResponse, error) {
	path := "/conversations.list"
	if req.Limit > 0 {
		path = fmt.Sprintf("%s?limit=%d", path, req.Limit)
	}
	var resp ListChannelsResponse
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("slack api error: %s", resp.Error)
	}
	return &resp, nil
}
