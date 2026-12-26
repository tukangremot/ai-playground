package postgres

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// UpsertRequest defines parameters for inserting or updating rows on conflict in PostgreSQL.
type UpsertRequest struct {
	Table           string           `json:"table"`
	ConflictColumns []string         `json:"conflict_columns"`
	Rows            []map[string]any `json:"rows"`
}

// UpsertResponse holds the total number of affected rows.
type UpsertResponse struct {
	RowsAffected int64 `json:"rows_affected"`
}

// Upsert performs an INSERT ... ON CONFLICT (...) DO UPDATE for the provided rows.
func (c *Client) Upsert(ctx context.Context, req UpsertRequest) (*UpsertResponse, error) {
	if req.Table == "" {
		return nil, fmt.Errorf("table is required")
	}
	if len(req.ConflictColumns) == 0 {
		return nil, fmt.Errorf("conflict_columns is required")
	}
	if len(req.Rows) == 0 {
		return &UpsertResponse{RowsAffected: 0}, nil
	}

	db, err := c.ensureDB(ctx)
	if err != nil {
		return nil, err
	}

	cols := make([]string, 0, len(req.Rows[0]))
	for k := range req.Rows[0] {
		cols = append(cols, k)
	}
	sort.Strings(cols)

	conflictSet := toSet(req.ConflictColumns)
	var updateClauses []string
	for _, col := range cols {
		if !conflictSet[col] {
			updateClauses = append(updateClauses, fmt.Sprintf("%s = EXCLUDED.%s", col, col))
		}
	}

	var valueGroups []string
	var args []any
	argIdx := 1
	for _, row := range req.Rows {
		placeholders := make([]string, len(cols))
		for i, col := range cols {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, row[col])
			argIdx++
		}
		valueGroups = append(valueGroups, "("+strings.Join(placeholders, ", ")+")")
	}

	conflictAction := "DO NOTHING"
	if len(updateClauses) > 0 {
		conflictAction = "DO UPDATE SET " + strings.Join(updateClauses, ", ")
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES %s ON CONFLICT (%s) %s",
		req.Table,
		strings.Join(cols, ", "),
		strings.Join(valueGroups, ", "),
		strings.Join(req.ConflictColumns, ", "),
		conflictAction,
	)

	res, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("execute upsert: %w", err)
	}
	affected, _ := res.RowsAffected()
	return &UpsertResponse{RowsAffected: affected}, nil
}
