package slack

import (
	"context"
	"fmt"
	"net/http"
)

// SendMessageRequest defines the payload for Slack chat.postMessage.
type SendMessageRequest struct {
	Channel string `json:"channel"`
	Text    string `json:"text"`
}

// SendMessageResponse represents the Slack chat.postMessage response.
type SendMessageResponse struct {
	OK      bool   `json:"ok"`
	Channel string `json:"channel"`
	TS      string `json:"ts"`
	Error   string `json:"error,omitempty"`
}

// SendMessage posts a message to a Slack channel.
func (c *Client) SendMessage(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	var resp SendMessageResponse
	if err := c.doRequest(ctx, http.MethodPost, "/chat.postMessage", req, &resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("slack api error: %s", resp.Error)
	}
	return &resp, nil
}
