package postgres

import (
	"context"
	"fmt"

	"tools"
)

// CapabilityFunc executes a PostgreSQL tool capability.
type CapabilityFunc func(ctx context.Context, input any) (any, error)

// Postgres wraps a PostgreSQL client and exposes its capabilities.
type Postgres struct {
	Capabilities  map[string]CapabilityFunc
	schemaSummary string
}

// SetSchemaSummary attaches inspected schema/table/column info to the tool's prompt output.
func (p *Postgres) SetSchemaSummary(summary string) {
	p.schemaSummary = summary
}

// Name returns the tool identifier.
func (p *Postgres) Name() string {
	return "postgres"
}

// Describe returns the capabilities along with their input and output structures.
func (p *Postgres) Describe() []tools.CapabilitySpec {
	return []tools.CapabilitySpec{
		{Name: "inspect_database", Method: "READ", Input: InspectDatabaseRequest{}, Output: InspectDatabaseResponse{}},
		{Name: "query", Method: "READ", Input: QueryRequest{}, Output: QueryResponse{}},
		{Name: "execute", Method: "WRITE", Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "insert", Method: "WRITE", Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "update", Method: "WRITE", Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "delete", Method: "WRITE", Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "upsert", Method: "WRITE", Input: UpsertRequest{}, Output: UpsertResponse{}},
	}
}

// FormatList returns a formatted list representation of the tool and its capabilities.
func (p *Postgres) FormatList() string {
	base := tools.FormatToolList(p)
	if p.schemaSummary == "" {
		return base
	}
	return base + "\n  - Database Schema:\n" + p.schemaSummary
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

// NewPostgres creates a PostgreSQL tool with registered capabilities.
func NewPostgres(client *Client) tools.Tools {
	return &Postgres{
		Capabilities: map[string]CapabilityFunc{
			"inspect_database": wrapCapability(client.InspectDatabase),
			"query":            wrapCapability(client.Query),
			"execute":          wrapCapability(client.Execute),
			"upsert":           wrapCapability(client.Upsert),
		},
	}
}
