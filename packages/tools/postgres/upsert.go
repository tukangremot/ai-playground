package postgres

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var validIdentRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)?$`)

func isValidIdentifier(s string) bool {
	return validIdentRe.MatchString(s)
}

// UpsertRequest defines parameters for inserting or updating rows on conflict in PostgreSQL.
type UpsertRequest struct {
	Table           string           `json:"table"`
	ConflictColumns []string         `json:"conflict_columns"`
	Rows            []map[string]any `json:"rows"`
}

// UpsertResponse holds the total number of affected rows.
// Note: PostgreSQL INSERT ... ON CONFLICT DO UPDATE reports combined affected rows
// and does not distinguish inserted rows from updated rows.
type UpsertResponse struct {
	RowsAffected int64 `json:"rows_affected"`
}

// Upsert performs an INSERT ... ON CONFLICT (...) DO UPDATE for the provided rows.
// Note: RowsAffected represents total inserted + updated rows combined.
func (c *Client) Upsert(ctx context.Context, req UpsertRequest) (*UpsertResponse, error) {
	if !isValidIdentifier(req.Table) {
		return nil, fmt.Errorf("invalid table identifier: %q", req.Table)
	}
	if len(req.ConflictColumns) == 0 {
		return nil, fmt.Errorf("conflict_columns is required")
	}
	for _, col := range req.ConflictColumns {
		if !isValidIdentifier(col) || strings.Contains(col, ".") {
			return nil, fmt.Errorf("invalid conflict column identifier: %q", col)
		}
	}
	if len(req.Rows) == 0 {
		return &UpsertResponse{RowsAffected: 0}, nil
	}

	cols := make([]string, 0, len(req.Rows[0]))
	for k := range req.Rows[0] {
		if !isValidIdentifier(k) || strings.Contains(k, ".") {
			return nil, fmt.Errorf("invalid column identifier: %q", k)
		}
		cols = append(cols, k)
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("rows must contain at least one column")
	}
	sort.Strings(cols)

	for i, row := range req.Rows[1:] {
		if len(row) != len(cols) {
			return nil, fmt.Errorf("row %d has %d columns, expected %d", i+1, len(row), len(cols))
		}
		for _, col := range cols {
			if _, ok := row[col]; !ok {
				return nil, fmt.Errorf("row %d missing column %q", i+1, col)
			}
		}
	}

	db, err := c.ensureDB(ctx)
	if err != nil {
		return nil, err
	}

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
