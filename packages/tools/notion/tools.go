package notion

import (
	"context"
	"fmt"

	"tools"
)

// CapabilityFunc executes a Notion tool capability.
type CapabilityFunc func(ctx context.Context, input any) (any, error)

// Notion wraps a Notion API client and exposes its capabilities.
type Notion struct {
	Capabilities map[string]CapabilityFunc
}

// Name returns the tool identifier.
func (n *Notion) Name() string {
	return "notion"
}

// Describe returns the capabilities along with their input and output structures.
func (n *Notion) Describe() []tools.CapabilitySpec {
	return []tools.CapabilitySpec{
		{Name: "search", Method: "READ", Description: "Search Notion pages and databases by title or keyword.", Tags: []string{"docs", "wiki"}, Input: SearchRequest{}, Output: SearchResponse{}},
		{Name: "query_database", Method: "READ", Description: "Query entries and properties from a Notion database.", Tags: []string{"notion_db", "records"}, Input: QueryDatabaseRequest{}, Output: QueryDatabaseResponse{}},
		{Name: "create_page", Method: "WRITE", Description: "Create a new Notion page or document.", Tags: []string{"publish", "doc"}, Input: CreatePageRequest{}, Output: CreatePageResponse{}},
	}
}

// FormatList returns a formatted list representation of the tool and its capabilities.
func (n *Notion) FormatList() string {
	return tools.FormatToolList(n)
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

// NewNotion creates a Notion tool with registered capabilities.
func NewNotion(client *Client) tools.Tools {
	return &Notion{
		Capabilities: map[string]CapabilityFunc{
			"search":         wrapCapability(client.Search),
			"query_database": wrapCapability(client.QueryDatabase),
			"create_page":    wrapCapability(client.CreatePage),
		},
	}
}
