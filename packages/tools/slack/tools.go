package slack

import (
	"context"
	"fmt"

	"tools"
)

// CapabilityFunc executes a Slack tool capability.
type CapabilityFunc func(ctx context.Context, input any) (any, error)

// Slack wraps a Slack API client and exposes its capabilities.
type Slack struct {
	Capabilities map[string]CapabilityFunc
}

// Name returns the tool identifier.
func (s *Slack) Name() string {
	return "slack"
}

// Describe returns the capabilities along with their input and output structures.
func (s *Slack) Describe() []tools.CapabilitySpec {
	return []tools.CapabilitySpec{
		{Name: "list_channels", Method: "READ", Description: "List public and private Slack channels in the workspace.", Tags: []string{"channels", "conversations"}, Input: ListChannelsRequest{}, Output: ListChannelsResponse{}},
		{Name: "send_message", Method: "WRITE", Description: "Post a notification, summary, or report message to a Slack channel.", Tags: []string{"notify", "report", "chat"}, Input: SendMessageRequest{}, Output: SendMessageResponse{}},
	}
}

// FormatList returns a formatted list representation of the tool and its capabilities.
func (s *Slack) FormatList() string {
	return tools.FormatToolList(s)
}

func wrapCapability[Req any, Resp any](fn func(context.Context, Req) (Resp, error)) CapabilityFunc {
	return func(ctx context.Context, input any) (any, error) {
		req, ok := input.(Req)
		if !ok {
			var zero Req
			return nil, fmt.Errorf("expected %T, got %T", zero, input)
		}
		return fn(ctx, req)
	}
}

// NewSlack creates a Slack tool with registered capabilities.
func NewSlack(client *Client) tools.Tools {
	return &Slack{
		Capabilities: map[string]CapabilityFunc{
			"list_channels": wrapCapability(client.ListChannels),
			"send_message":  wrapCapability(client.SendMessage),
		},
	}
}
