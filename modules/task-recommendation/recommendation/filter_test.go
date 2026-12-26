package recommendation

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"llm"
	"tools"
	"tools/notion"
	"tools/postgres"
	"tools/shopee"
	"tools/slack"
)

func allTestTools() []tools.Tools {
	return []tools.Tools{
		shopee.NewShopee(shopee.NewClient(shopee.Config{})),
		postgres.NewPostgres(&postgres.Client{}),
		slack.NewSlack(slack.NewClient(slack.Config{})),
		notion.NewNotion(notion.NewClient(notion.Config{})),
	}
}

func flattenCapabilities(list []tools.Tools) map[string]bool {
	out := make(map[string]bool)
	for _, t := range list {
		for _, c := range t.Describe() {
			out[t.Name()+"."+c.Name] = true
		}
	}
	return out
}

func computeRecallPrecision(retrieved map[string]bool, expected []string) (recall, precision float64, misses int) {
	if len(expected) == 0 {
		return 1, 1, 0
	}
	hits := 0
	for _, exp := range expected {
		if retrieved[exp] {
			hits++
		} else {
			misses++
		}
	}
	recall = float64(hits) / float64(len(expected))
	if len(retrieved) > 0 {
		precision = float64(hits) / float64(len(retrieved))
	}
	return recall, precision, misses
}

func TestExpandQuery(t *testing.T) {
	q := expandQuery("Rekap data penjualan dari shopee")
	for _, want := range []string{"sales", "orders", "order_list", "order_detail", "escrow"} {
		if !containsWord(q, want) {
			t.Fatalf("expected expanded query %q to contain %q", q, want)
		}
	}
}

func containsWord(s, word string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(word))
}

func TestZeroScoreFilteringDropsIrrelevantSmallTools(t *testing.T) {
	all := allTestTools()
	var trace []DebugStep
	res, _, err := FilterTools(context.Background(), all, "Retrieve Shopee orders", FilterBM25Enriched, nil, &trace)
	if err != nil {
		t.Fatalf("FilterTools error: %v", err)
	}
	got := flattenCapabilities(res)
	for k := range got {
		if len(k) >= 7 && k[:7] == "notion." {
			t.Fatalf("expected notion to be filtered out (zero score), but got %s", k)
		}
	}
	if !got["shopee.get_order_list"] {
		t.Fatalf("expected shopee.get_order_list in candidates, got %v", got)
	}
}

func TestBaselineBM25Regression(t *testing.T) {
	all := allTestTools()
	res, _, err := FilterTools(context.Background(), all, "update stock", FilterBM25, nil, nil)
	if err != nil {
		t.Fatalf("FilterTools error: %v", err)
	}
	got := flattenCapabilities(res)
	if !got["shopee.update_stock"] {
		t.Fatalf("expected baseline bm25 to include shopee.update_stock, got %v", got)
	}
}

type mockRouterLLM struct {
	response string
}

func (m *mockRouterLLM) Chat(_ context.Context, _ string) (string, error) {
	return m.response, nil
}

func (m *mockRouterLLM) ChatWithUsage(_ context.Context, _ string) (llm.ChatResult, error) {
	return llm.ChatResult{Content: m.response}, nil
}

func (m *mockRouterLLM) Embed(_ context.Context, _ string, inputs []string) ([][]float64, error) {
	return make([][]float64, len(inputs)), nil
}

func TestHybridReceivesAndRetainsShopeeOrderCapabilities(t *testing.T) {
	all := allTestTools()
	instruction := "rekap data penjualan dari shopee ke database dan ubah stok ke database. dan kirim laporan hasil pengerjaannya ke slack"
	mock := &mockRouterLLM{
		response: `["shopee.get_order_list", "shopee.get_order_detail", "shopee.update_stock", "postgres.upsert", "postgres.update", "slack.send_message"]`,
	}

	var trace []DebugStep
	res, _, err := FilterTools(context.Background(), all, instruction, FilterHybrid, mock, &trace)
	if err != nil {
		t.Fatalf("FilterHybrid error: %v", err)
	}

	got := flattenCapabilities(res)
	for _, req := range []string{"shopee.get_order_list", "shopee.get_order_detail", "postgres.upsert", "slack.send_message"} {
		if !got[req] {
			t.Fatalf("expected %s in FilterHybrid final selection, got %v", req, got)
		}
	}
	for k := range got {
		if strings.HasPrefix(k, "notion.") {
			t.Fatalf("expected notion to be excluded, got %s", k)
		}
	}
}

func TestBenchmarkScenarios(t *testing.T) {
	scenarios := []struct {
		name     string
		query    string
		expected []string
	}{
		{
			name:     "A_Shopee_Order_Sync_EN",
			query:    "Retrieve Shopee orders from the last 30 days with item and payment details, save them into PostgreSQL, update existing records without creating duplicates",
			expected: []string{"shopee.get_order_list", "shopee.get_order_detail", "shopee.get_escrow_detail", "postgres.query", "postgres.upsert"},
		},
		{
			name:     "A2_Shopee_Order_Sync_ID",
			query:    "Rekap data penjualan dari shopee beserta detail pesanan dan pembayaran, simpan ke database postgresql tanpa duplikat",
			expected: []string{"shopee.get_order_list", "shopee.get_order_detail", "shopee.get_escrow_detail", "postgres.query", "postgres.upsert"},
		},
		{
			name:     "B_Sales_And_Stock_Update",
			query:    "Retrieve Shopee orders from the last 7 days, calculate units sold, update PostgreSQL inventory",
			expected: []string{"shopee.get_order_list", "shopee.get_order_detail", "postgres.query", "postgres.update"},
		},
		{
			name:     "C_Product_Sync",
			query:    "Retrieve active Shopee products and insert missing products into PostgreSQL without creating duplicates",
			expected: []string{"shopee.get_item_list", "postgres.query", "postgres.upsert"},
		},
		{
			name:     "E_Transaction_Payment_Reporting",
			query:    "Retrieve last month's orders, payment details, escrow, discounts, commissions, and shipping costs. Save or update the records in PostgreSQL",
			expected: []string{"shopee.get_order_list", "shopee.get_order_detail", "shopee.get_escrow_detail", "postgres.query", "postgres.upsert"},
		},
	}

	methods := []FilterMethod{FilterBM25, FilterBM25Enriched, FilterBM25QE}
	all := allTestTools()

	for _, m := range methods {
		var sumRecall, sumPrecision float64
		totalMisses := 0
		for _, sc := range scenarios {
			res, _, err := FilterTools(context.Background(), all, sc.query, m, nil, nil)
			if err != nil {
				t.Fatalf("method %s scenario %s error: %v", m, sc.name, err)
			}
			got := flattenCapabilities(res)
			rec, prec, misses := computeRecallPrecision(got, sc.expected)
			sumRecall += rec
			sumPrecision += prec
			totalMisses += misses
			t.Logf("[%s] %-32s recall=%.2f precision=%.2f misses=%d cands=%d",
				m, sc.name, rec, prec, misses, len(got))
		}
		n := float64(len(scenarios))
		fmt.Printf("SUMMARY method=%-14s avg_recall=%.3f avg_precision=%.3f total_misses=%d\n",
			m, sumRecall/n, sumPrecision/n, totalMisses)
	}
}
