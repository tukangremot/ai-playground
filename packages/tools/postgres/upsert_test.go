package postgres

import (
	"context"
	"testing"
)

func TestUpsertValidation(t *testing.T) {
	c := &Client{}
	ctx := context.Background()

	// Empty rows returns 0 without touching DB
	resp, err := c.Upsert(ctx, UpsertRequest{
		Table:           "bronze.orders",
		ConflictColumns: []string{"order_sn"},
		Rows:            nil,
	})
	if err != nil || resp.RowsAffected != 0 {
		t.Fatalf("expected 0 rows affected for empty rows, got resp=%+v err=%v", resp, err)
	}

	// Invalid table identifier
	if _, err := c.Upsert(ctx, UpsertRequest{
		Table:           "orders; DROP TABLE users;--",
		ConflictColumns: []string{"id"},
		Rows:            []map[string]any{{"id": 1}},
	}); err == nil {
		t.Fatal("expected error for invalid table identifier")
	}

	// Missing conflict_columns
	if _, err := c.Upsert(ctx, UpsertRequest{
		Table: "orders",
		Rows:  []map[string]any{{"id": 1}},
	}); err == nil {
		t.Fatal("expected error for missing conflict_columns")
	}

	// Invalid column identifier
	if _, err := c.Upsert(ctx, UpsertRequest{
		Table:           "orders",
		ConflictColumns: []string{"id"},
		Rows:            []map[string]any{{"id": 1, "bad col!": "x"}},
	}); err == nil {
		t.Fatal("expected error for invalid column identifier")
	}

	// Inconsistent rows
	if _, err := c.Upsert(ctx, UpsertRequest{
		Table:           "orders",
		ConflictColumns: []string{"id"},
		Rows: []map[string]any{
			{"id": 1, "total": 100},
			{"id": 2, "amount": 200},
		},
	}); err == nil {
		t.Fatal("expected error for inconsistent row columns")
	}
}
