package eval

import (
	"testing"
)

func TestCanonicalize(t *testing.T) {
	cases := map[string]string{
		"get_order_list":        "shopee.get_order_list",
		"  SHOPEE.Get_Order_List ": "shopee.get_order_list",
		"upsert":                "postgres.upsert",
		"slack.send_message":    "slack.send_message",
		"":                      "",
	}
	for in, want := range cases {
		if got := Canonicalize(in); got != want {
			t.Fatalf("Canonicalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEvaluateMetrics(t *testing.T) {
	tc := BenchmarkCase{
		ID:                   "test_1",
		ExpectedCapabilities: []string{"shopee.get_order_list", "shopee.get_order_detail", "postgres.upsert"},
		OptionalCapabilities: []string{"postgres.query"},
	}

	// 2 TP, 1 FP (notion.search), 1 FN (shopee.get_order_detail), 1 optional (postgres.query ignored)
	selected := []string{"shopee.get_order_list", "postgres.upsert", "postgres.query", "notion.search"}
	m := Evaluate(selected, tc, 1000, 500)

	if m.TruePositives != 2 || m.FalsePositives != 1 || m.FalseNegatives != 1 {
		t.Fatalf("unexpected counts: TP=%d FP=%d FN=%d", m.TruePositives, m.FalsePositives, m.FalseNegatives)
	}
	if m.MissingCount != 1 || m.MissingCapabilities[0] != "shopee.get_order_detail" {
		t.Fatalf("unexpected missing: %+v", m.MissingCapabilities)
	}
	if m.UnnecessaryCount != 1 || m.UnnecessaryCapabilities[0] != "notion.search" {
		t.Fatalf("unexpected unnecessary: %+v", m.UnnecessaryCapabilities)
	}
	if m.Precision != 0.667 || m.Recall != 0.667 || m.F1 != 0.667 {
		t.Fatalf("unexpected P/R/F1: P=%.3f R=%.3f F1=%.3f", m.Precision, m.Recall, m.F1)
	}
}

func TestEvaluateEmptySelectionAndEmptyGroundTruth(t *testing.T) {
	tc := BenchmarkCase{
		ID:                   "test_empty_sel",
		ExpectedCapabilities: []string{"shopee.get_order_list"},
	}
	m := Evaluate(nil, tc, 0, 0)
	if m.Precision != 0 || m.Recall != 0 || m.F1 != 0 || m.MissingCount != 1 {
		t.Fatalf("unexpected empty selection metrics: %+v", m)
	}

	emptyTC := BenchmarkCase{ID: "test_empty_gt"}
	m2 := Evaluate(nil, emptyTC, 0, 0)
	if m2.Precision != 1 || m2.Recall != 1 || m2.F1 != 1 {
		t.Fatalf("expected 1.0 for both empty, got %+v", m2)
	}
}

func TestDefaultBenchmarksCount(t *testing.T) {
	bms := DefaultBenchmarks()
	if len(bms) < 20 {
		t.Fatalf("expected at least 20 benchmarks, got %d", len(bms))
	}
}
