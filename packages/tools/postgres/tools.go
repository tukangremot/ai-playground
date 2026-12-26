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
		{Name: "inspect_database", Method: "READ", Description: "Inspect PostgreSQL schemas, tables, and column definitions.", Tags: []string{"schema", "metadata", "columns"}, Input: InspectDatabaseRequest{}, Output: InspectDatabaseResponse{}},
		{Name: "query", Method: "READ", Description: "Run a read-only SQL SELECT query to fetch rows from PostgreSQL tables.", Tags: []string{"select", "read", "report"}, Input: QueryRequest{}, Output: QueryResponse{}},
		{Name: "execute", Method: "WRITE", Description: "Execute a raw SQL statement or DDL command against PostgreSQL.", Tags: []string{"sql", "ddl"}, Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "insert", Method: "WRITE", Description: "Insert new rows into a PostgreSQL table.", Tags: []string{"create", "append"}, Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "update", Method: "WRITE", Description: "Update existing rows in a PostgreSQL table.", Tags: []string{"modify", "inventory"}, Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "delete", Method: "WRITE", Description: "Delete rows from a PostgreSQL table.", Tags: []string{"remove", "cleanup"}, Input: ExecuteRequest{}, Output: ExecuteResponse{}},
		{Name: "upsert", Method: "WRITE", Description: "Insert or update PostgreSQL rows on conflict without creating duplicates.", Tags: []string{"sync", "deduplicate", "on_conflict"}, Input: UpsertRequest{}, Output: UpsertResponse{}},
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
