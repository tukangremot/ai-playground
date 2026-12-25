package postgres

import (
	"context"
	"fmt"
)

// InspectDatabaseRequest defines optional filters for inspecting PostgreSQL schemas and tables.
type InspectDatabaseRequest struct {
	Schema  string   `json:"schema,omitempty"`
	Schemas []string `json:"schemas,omitempty"`
	Tables  []string `json:"tables,omitempty"`
}

// ColumnInfo describes a table column in PostgreSQL.
type ColumnInfo struct {
	Name       string `json:"name"`
	DataType   string `json:"data_type"`
	IsNullable bool   `json:"is_nullable"`
	Default    string `json:"default,omitempty"`
}

// TableInfo describes a table and its columns.
type TableInfo struct {
	Schema  string       `json:"schema"`
	Name    string       `json:"name"`
	Type    string       `json:"type"`
	Columns []ColumnInfo `json:"columns"`
}

// InspectDatabaseResponse holds all discovered schemas and tables with their column structures.
type InspectDatabaseResponse struct {
	Schemas []string    `json:"schemas"`
	Tables  []TableInfo `json:"tables"`
}

// InspectDatabase retrieves all non-system schemas, tables, and column structures.
func (c *Client) InspectDatabase(ctx context.Context, req InspectDatabaseRequest) (*InspectDatabaseResponse, error) {
	db, err := c.ensureDB(ctx)
	if err != nil {
		return nil, err
	}

	schemaRows, err := db.QueryContext(ctx, `
		SELECT schema_name
		FROM information_schema.schemata
		WHERE schema_name NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		ORDER BY schema_name
	`)
	if err != nil {
		return nil, fmt.Errorf("query schemas: %w", err)
	}
	defer schemaRows.Close()

	allowedSchemas := toSet(req.Schemas)
	if req.Schema != "" {
		allowedSchemas[req.Schema] = true
	}
	allowedTables := toSet(req.Tables)

	var schemas []string
	for schemaRows.Next() {
		var s string
		if err := schemaRows.Scan(&s); err != nil {
			return nil, fmt.Errorf("scan schema: %w", err)
		}
		if len(allowedSchemas) == 0 || allowedSchemas[s] {
			schemas = append(schemas, s)
		}
	}
	if err := schemaRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schemas: %w", err)
	}

	tableRows, err := db.QueryContext(ctx, `
		SELECT table_schema, table_name, table_type
		FROM information_schema.tables
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		ORDER BY table_schema, table_name
	`)
	if err != nil {
		return nil, fmt.Errorf("query tables: %w", err)
	}
	defer tableRows.Close()

	var tables []TableInfo
	tableIdx := make(map[string]int)
	for tableRows.Next() {
		var t TableInfo
		if err := tableRows.Scan(&t.Schema, &t.Name, &t.Type); err != nil {
			return nil, fmt.Errorf("scan table: %w", err)
		}
		if len(allowedSchemas) > 0 && !allowedSchemas[t.Schema] {
			continue
		}
		key := t.Schema + "." + t.Name
		if len(allowedTables) > 0 && !allowedTables[t.Name] && !allowedTables[key] {
			continue
		}
		tableIdx[key] = len(tables)
		tables = append(tables, t)
	}
	if err := tableRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tables: %w", err)
	}

	colRows, err := db.QueryContext(ctx, `
		SELECT table_schema, table_name, column_name, data_type, is_nullable, COALESCE(column_default, '')
		FROM information_schema.columns
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		ORDER BY table_schema, table_name, ordinal_position
	`)
	if err != nil {
		return nil, fmt.Errorf("query columns: %w", err)
	}
	defer colRows.Close()

	for colRows.Next() {
		var schema, table, nullable string
		var col ColumnInfo
		if err := colRows.Scan(&schema, &table, &col.Name, &col.DataType, &nullable, &col.Default); err != nil {
			return nil, fmt.Errorf("scan column: %w", err)
		}
		col.IsNullable = nullable == "YES"
		if idx, ok := tableIdx[schema+"."+table]; ok {
			tables[idx].Columns = append(tables[idx].Columns, col)
		}
	}
	if err := colRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate columns: %w", err)
	}

	return &InspectDatabaseResponse{
		Schemas: schemas,
		Tables:  tables,
	}, nil
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		if item != "" {
			set[item] = true
		}
	}
	return set
}
