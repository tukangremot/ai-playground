package shopee

import (
	"context"
	"net/http"
)

const sendMessagePath = "/api/v2/sellerchat/send_message"

// SendMessageContent represents the message body for sellerchat.send_message.
type SendMessageContent struct {
	Text string `json:"text,omitempty"`
}

// SendMessageRequest defines the request body for Shopee v2.sellerchat.send_message.
type SendMessageRequest struct {
	ToID        int64              `json:"to_id"`
	MessageType string             `json:"message_type"`
	Content     SendMessageContent `json:"content"`
}

// SendMessageResponse represents the Shopee v2.sellerchat.send_message response.
type SendMessageResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Response  struct {
		MessageID      string `json:"message_id"`
		ConversationID string `json:"conversation_id"`
	} `json:"response"`
}

// SendMessage sends a chat message to a buyer on Shopee.
func (c *Client) SendMessage(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
	var resp SendMessageResponse
	if err := c.doRequest(ctx, http.MethodPost, sendMessagePath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
