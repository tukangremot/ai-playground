package shopee

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const getConversationListPath = "/api/v2/sellerchat/get_conversation_list"

// GetConversationListRequest defines query parameters for Shopee v2.sellerchat.get_conversation_list.
type GetConversationListRequest struct {
	Direction string `json:"direction"`
	Type      string `json:"type"`
	PageSize  int    `json:"page_size,omitempty"`
}

// ConversationEntry represents a chat conversation summary.
type ConversationEntry struct {
	ConversationID string `json:"conversation_id"`
	ToID           int64  `json:"to_id"`
	ToName         string `json:"to_name"`
	UnreadCount    int    `json:"unread_count"`
	LastMessage    string `json:"latest_message_content"`
}

// GetConversationListResponse represents the Shopee v2.sellerchat.get_conversation_list response.
type GetConversationListResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		Conversations []ConversationEntry `json:"conversations"`
	} `json:"response"`
}

// GetConversationList fetches seller chat conversations from Shopee.
func (c *Client) GetConversationList(ctx context.Context, req GetConversationListRequest) (*GetConversationListResponse, error) {
	q := url.Values{}
	if req.Direction != "" {
		q.Set("direction", req.Direction)
	}
	if req.Type != "" {
		q.Set("type", req.Type)
	}
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(req.PageSize))
	}

	var resp GetConversationListResponse
	if err := c.doRequest(ctx, http.MethodGet, getConversationListPath, q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
