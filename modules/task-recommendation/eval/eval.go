package eval

import (
	"math"
	"strings"
)

// BenchmarkCase defines a ground-truth task instruction and its expected capabilities.
type BenchmarkCase struct {
	ID                   string   `json:"id"`
	Instruction          string   `json:"instruction"`
	ExpectedCapabilities []string `json:"expected_capabilities"`
	OptionalCapabilities []string `json:"optional_capabilities,omitempty"`
	ExcludedCapabilities []string `json:"excluded_capabilities,omitempty"`
	ExpectedToolSequence []string `json:"expected_tool_sequence,omitempty"`
	ExpectedOutcome      string   `json:"expected_outcome"`
	Category             string   `json:"category"`
	Difficulty           string   `json:"difficulty"`
}

// Metrics holds objective evaluation scores for a capability selection result.
type Metrics struct {
	Precision               float64  `json:"precision"`
	Recall                  float64  `json:"recall"`
	F1                      float64  `json:"f1"`
	Coverage                float64  `json:"coverage"`
	TruePositives           int      `json:"true_positives"`
	FalsePositives          int      `json:"false_positives"`
	FalseNegatives          int      `json:"false_negatives"`
	UnnecessaryCount        int      `json:"unnecessary_count"`
	MissingCount            int      `json:"missing_count"`
	MissingCapabilities     []string `json:"missing_capabilities"`
	UnnecessaryCapabilities []string `json:"unnecessary_capabilities"`
	TaskCompleteness        float64  `json:"task_completeness"`
	TotalTokens             int      `json:"total_tokens"`
	DurationMs              int64    `json:"duration_ms"`
	TokensPerF1             float64  `json:"tokens_per_f1"`
}

var explicitAliases = map[string]string{
	"get_order_list":      "shopee.get_order_list",
	"get_order_detail":    "shopee.get_order_detail",
	"get_escrow_detail":   "shopee.get_escrow_detail",
	"get_item_list":       "shopee.get_item_list",
	"get_item_base_info":  "shopee.get_item_base_info",
	"get_return_list":     "shopee.get_return_list",
	"get_tracking_number": "shopee.get_tracking_number",
	"get_discount_list":   "shopee.get_discount_list",
	"get_voucher_list":    "shopee.get_voucher_list",
	"update_stock":        "shopee.update_stock",
	"update_price":        "shopee.update_price",
	"ship_order":          "shopee.ship_order",
	"inspect_database":    "postgres.inspect_database",
	"upsert":              "postgres.upsert",
	"list_channels":       "slack.list_channels",
	"query_database":      "notion.query_database",
	"create_page":         "notion.create_page",
}

// Canonicalize normalizes a capability identifier without fuzzy matching.
func Canonicalize(capID string) string {
	norm := strings.ToLower(strings.TrimSpace(capID))
	if norm == "" {
		return ""
	}
	if strings.Contains(norm, ".") {
		return norm
	}
	if mapped, ok := explicitAliases[norm]; ok {
		return mapped
	}
	return norm
}

// Evaluate computes Precision, Recall, F1, Coverage, and efficiency metrics
// against a ground-truth BenchmarkCase.
func Evaluate(selected []string, tc BenchmarkCase, totalTokens int, durationMs int64) Metrics {
	expectedSet := make(map[string]bool, len(tc.ExpectedCapabilities))
	for _, c := range tc.ExpectedCapabilities {
		if canon := Canonicalize(c); canon != "" {
			expectedSet[canon] = true
		}
	}

	optionalSet := make(map[string]bool, len(tc.OptionalCapabilities))
	for _, c := range tc.OptionalCapabilities {
		if canon := Canonicalize(c); canon != "" {
			optionalSet[canon] = true
		}
	}

	selectedSet := make(map[string]bool, len(selected))
	for _, c := range selected {
		if canon := Canonicalize(c); canon != "" {
			selectedSet[canon] = true
		}
	}

	var tp, fp, fn int
	var unnecessary []string
	for sel := range selectedSet {
		if expectedSet[sel] {
			tp++
		} else if !optionalSet[sel] {
			fp++
			unnecessary = append(unnecessary, sel)
		}
	}

	var missing []string
	for exp := range expectedSet {
		if !selectedSet[exp] {
			fn++
			missing = append(missing, exp)
		}
	}

	var precision, recall, f1, coverage float64
	if tp+fp > 0 {
		precision = float64(tp) / float64(tp+fp)
	}
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
		coverage = recall
	} else if len(expectedSet) == 0 && len(selectedSet) == 0 {
		precision = 1
		recall = 1
		coverage = 1
	}
	if precision+recall > 0 {
		f1 = 2 * precision * recall / (precision + recall)
	}

	var tokensPerF1 float64
	if f1 > 0 && totalTokens > 0 {
		tokensPerF1 = math.Round((float64(totalTokens)/(f1*100))*100) / 100
	}

	return Metrics{
		Precision:               round3(precision),
		Recall:                  round3(recall),
		F1:                      round3(f1),
		Coverage:                round3(coverage),
		TruePositives:           tp,
		FalsePositives:          fp,
		FalseNegatives:          fn,
		UnnecessaryCount:        len(unnecessary),
		MissingCount:            len(missing),
		MissingCapabilities:     missing,
		UnnecessaryCapabilities: unnecessary,
		TaskCompleteness:        round3(coverage),
		TotalTokens:             totalTokens,
		DurationMs:              durationMs,
		TokensPerF1:             tokensPerF1,
	}
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
