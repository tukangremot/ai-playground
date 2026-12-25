package postgres

import (
	"context"
	"fmt"
)

// ExecuteRequest defines a write/DDL SQL statement (INSERT, UPDATE, DELETE, CREATE TABLE, etc.).
type ExecuteRequest struct {
	SQL  string `json:"sql"`
	Args []any  `json:"args,omitempty"`
}

// ExecuteResponse holds the number of affected rows.
type ExecuteResponse struct {
	RowsAffected int64 `json:"rows_affected"`
}

// Execute runs a non-query SQL statement (INSERT, UPDATE, DELETE, DDL).
func (c *Client) Execute(ctx context.Context, req ExecuteRequest) (*ExecuteResponse, error) {
	db, err := c.ensureDB(ctx)
	if err != nil {
		return nil, err
	}

	res, err := db.ExecContext(ctx, req.SQL, req.Args...)
	if err != nil {
		return nil, fmt.Errorf("execute statement: %w", err)
	}
	affected, _ := res.RowsAffected()
	return &ExecuteResponse{RowsAffected: affected}, nil
}
