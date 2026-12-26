package recommendation

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"llm"
	"tools"
)

// FilterMethod selects how tools/capabilities are filtered before calling the LLM.
type FilterMethod string

const (
	FilterNone      FilterMethod = "none"
	FilterBM25      FilterMethod = "bm25"
	FilterEmbedding FilterMethod = "embedding"
	FilterRouter    FilterMethod = "router"
	FilterHybrid    FilterMethod = "hybrid"
	FilterBM25Deps  FilterMethod = "bm25_deps"
)

const defaultTopK = 6

type filteredTool struct {
	base   tools.Tools
	caps   []tools.CapabilitySpec
	schema string
}

func (f *filteredTool) Name() string { return f.base.Name() }

func (f *filteredTool) Describe() []tools.CapabilitySpec { return f.caps }

func (f *filteredTool) FormatList() string {
	out := tools.FormatToolList(f)
	if f.schema != "" {
		out += "\n" + f.schema
	}
	return out
}

func extractSchemaSuffix(t tools.Tools) string {
	full := t.FormatList()
	if idx := strings.Index(full, "  - Database Schema:"); idx != -1 {
		return full[idx:]
	}
	return ""
}

// FilterTools filters each tool's capabilities using the requested method and appends inner spans to trace.
func FilterTools(ctx context.Context, allTools []tools.Tools, instruction string, method FilterMethod, llmClient llm.Client, trace *[]DebugStep) ([]tools.Tools, any, error) {
	switch method {
	case FilterNone, "":
		return allTools, nil, nil
	case FilterBM25:
		return filterToolsBM25(allTools, instruction, defaultTopK, trace), nil, nil
	case FilterEmbedding:
		res, err := filterToolsEmbedding(ctx, allTools, instruction, defaultTopK, llmClient, trace)
		return res, nil, err
	case FilterRouter:
		return filterToolsRouter(ctx, allTools, instruction, llmClient, trace)
	case FilterHybrid:
		narrowed := filterToolsBM25(allTools, instruction, 10, trace)
		return filterToolsRouter(ctx, narrowed, instruction, llmClient, trace)
	case FilterBM25Deps:
		bm25Tools := filterToolsBM25(allTools, instruction, defaultTopK, trace)
		return expandDependencies(allTools, bm25Tools, trace), nil, nil
	default:
		return nil, nil, fmt.Errorf("unknown filter method: %s", method)
	}
}

var synonymMap = map[string][]string{
	"penjualan":   {"order", "orders", "sales", "item"},
	"pesanan":     {"order", "orders", "unpaid", "ship", "tracking"},
	"order":       {"order", "orders", "escrow"},
	"unpaid":      {"order", "orders", "escrow"},
	"bayar":       {"order", "escrow", "payment"},
	"pembayaran":  {"order", "escrow", "payment"},
	"stok":        {"stock", "item", "model"},
	"harga":       {"price", "discount", "voucher"},
	"produk":      {"item", "product", "category", "model"},
	"barang":      {"item", "product", "return"},
	"diskon":      {"discount", "voucher", "price"},
	"kirim":       {"ship", "tracking", "logistics"},
	"pengiriman":  {"ship", "tracking", "logistics"},
	"retur":       {"return", "dispute"},
	"chat":        {"conversation", "message"},
	"pesan":       {"conversation", "message"},
	"database":    {"query", "execute", "inspect_database"},
	"postgres":    {"query", "execute", "inspect_database"},
	"tabel":       {"query", "execute", "inspect_database"},
	"simpan":      {"execute", "insert", "update"},
	"log":         {"execute", "insert", "query"},
	"rekap":       {"order", "query", "execute"},
	"cek":         {"get", "list", "query", "inspect_database"},
	"check":       {"get", "list", "query", "inspect_database"},
}

func tokenize(text string) []string {
	replacer := strings.NewReplacer("_", " ", "-", " ", ".", " ", ",", " ", ":", " ", "(", " ", ")", " ", "/", " ")
	cleaned := replacer.Replace(strings.ToLower(text))
	raw := strings.Fields(cleaned)
	seen := make(map[string]bool, len(raw))
	var out []string
	for _, tok := range raw {
		if len(tok) < 2 {
			continue
		}
		if !seen[tok] {
			seen[tok] = true
			out = append(out, tok)
		}
		if syns, ok := synonymMap[tok]; ok {
			for _, s := range syns {
				if !seen[s] {
					seen[s] = true
					out = append(out, s)
				}
			}
		}
	}
	return out
}

func capabilityDoc(toolName string, cap tools.CapabilitySpec) string {
	return toolName + " " + cap.Name
}

func filterToolsBM25(allTools []tools.Tools, instruction string, topK int, trace *[]DebugStep) []tools.Tools {
	tTok := time.Now()
	queryTokens := tokenize(instruction)
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function:   "tokenize",
			Input:      map[string]any{"instruction": instruction},
			Output:     map[string]any{"tokens": queryTokens},
			DurationMs: time.Since(tTok).Milliseconds(),
		})
	}
	if len(queryTokens) == 0 {
		return allTools
	}

	// Build corpus across all capabilities for IDF.
	type docEntry struct {
		toolIdx int
		cap     tools.CapabilitySpec
		tokens  []string
		tf      map[string]int
	}
	var docs []docEntry
	df := make(map[string]int)
	totalLen := 0

	for ti, t := range allTools {
		for _, c := range t.Describe() {
			toks := tokenize(capabilityDoc(t.Name(), c))
			tf := make(map[string]int, len(toks))
			for _, tok := range toks {
				tf[tok]++
			}
			for tok := range tf {
				df[tok]++
			}
			totalLen += len(toks)
			docs = append(docs, docEntry{toolIdx: ti, cap: c, tokens: toks, tf: tf})
		}
	}
	if len(docs) == 0 {
		return allTools
	}

	avgDL := float64(totalLen) / float64(len(docs))
	const k1 = 1.5
	const b = 0.75
	n := float64(len(docs))

	type scoredCap struct {
		cap   tools.CapabilitySpec
		score float64
	}
	byTool := make([][]scoredCap, len(allTools))
	for _, d := range docs {
		score := 0.0
		dl := float64(len(d.tokens))
		for _, q := range queryTokens {
			freq := float64(d.tf[q])
			if freq == 0 {
				continue
			}
			idf := math.Log(1.0 + (n-float64(df[q])+0.5)/(float64(df[q])+0.5))
			num := freq * (k1 + 1.0)
			den := freq + k1*(1.0-b+b*(dl/avgDL))
			score += idf * (num / den)
		}
		byTool[d.toolIdx] = append(byTool[d.toolIdx], scoredCap{cap: d.cap, score: score})
	}

	out := make([]tools.Tools, 0, len(allTools))
	for ti, t := range allTools {
		scored := byTool[ti]
		sort.SliceStable(scored, func(i, j int) bool {
			return scored[i].score > scored[j].score
		})
		limit := topK
		if limit > len(scored) {
			limit = len(scored)
		}
		kept := make([]tools.CapabilitySpec, 0, limit)
		for i := 0; i < limit; i++ {
			kept = append(kept, scored[i].cap)
		}
		log.Printf("filter[bm25]: tool=%s kept=%d/%d", t.Name(), len(kept), len(scored))
		out = append(out, &filteredTool{base: t, caps: kept, schema: extractSchemaSuffix(t)})
	}
	return out
}

var (
	embedCacheMu sync.RWMutex
	embedCache   = make(map[string][]float64)
)

func cosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func filterToolsEmbedding(ctx context.Context, allTools []tools.Tools, instruction string, topK int, llmClient llm.Client, trace *[]DebugStep) ([]tools.Tools, error) {
	model := os.Getenv("OPENAI_EMBEDDING_MODEL")
	var missingKeys []string
	var missingTexts []string

	embedCacheMu.RLock()
	for _, t := range allTools {
		for _, c := range t.Describe() {
			key := t.Name() + "." + c.Name
			if _, ok := embedCache[key]; !ok {
				missingKeys = append(missingKeys, key)
				missingTexts = append(missingTexts, capabilityDoc(t.Name(), c))
			}
		}
	}
	embedCacheMu.RUnlock()

	if len(missingTexts) > 0 {
		tEmb := time.Now()
		vecs, err := llmClient.Embed(ctx, model, missingTexts)
		if err != nil {
			return nil, fmt.Errorf("embed capabilities: %w", err)
		}
		if trace != nil {
			*trace = append(*trace, DebugStep{
				Function:   "llmClient.Embed(capabilities)",
				Input:      map[string]any{"count": len(missingTexts)},
				Output:     map[string]any{"vectors": len(vecs)},
				DurationMs: time.Since(tEmb).Milliseconds(),
			})
		}
		embedCacheMu.Lock()
		for i, k := range missingKeys {
			if i < len(vecs) {
				embedCache[k] = vecs[i]
			}
		}
		embedCacheMu.Unlock()
	}

	tQ := time.Now()
	qVecs, err := llmClient.Embed(ctx, model, []string{instruction})
	if err != nil {
		return nil, fmt.Errorf("embed instruction: %w", err)
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function:   "llmClient.Embed(instruction)",
			Input:      map[string]any{"instruction": instruction},
			Output:     map[string]any{"dims": len(qVecs[0])},
			DurationMs: time.Since(tQ).Milliseconds(),
		})
	}
	if len(qVecs) == 0 {
		return allTools, nil
	}
	qVec := qVecs[0]

	out := make([]tools.Tools, 0, len(allTools))
	embedCacheMu.RLock()
	defer embedCacheMu.RUnlock()

	for _, t := range allTools {
		type scoredCap struct {
			cap   tools.CapabilitySpec
			score float64
		}
		caps := t.Describe()
		scored := make([]scoredCap, 0, len(caps))
		for _, c := range caps {
			key := t.Name() + "." + c.Name
			scored = append(scored, scoredCap{cap: c, score: cosineSimilarity(qVec, embedCache[key])})
		}
		sort.SliceStable(scored, func(i, j int) bool {
			return scored[i].score > scored[j].score
		})
		limit := topK
		if limit > len(scored) {
			limit = len(scored)
		}
		kept := make([]tools.CapabilitySpec, 0, limit)
		for i := 0; i < limit; i++ {
			kept = append(kept, scored[i].cap)
		}
		log.Printf("filter[embedding]: tool=%s kept=%d/%d", t.Name(), len(kept), len(scored))
		out = append(out, &filteredTool{base: t, caps: kept, schema: extractSchemaSuffix(t)})
	}
	return out, nil
}

func filterToolsRouter(ctx context.Context, allTools []tools.Tools, instruction string, llmClient llm.Client, trace *[]DebugStep) ([]tools.Tools, any, error) {
	var list strings.Builder
	for _, t := range allTools {
		for _, c := range t.Describe() {
			if c.Method != "" {
				fmt.Fprintf(&list, "- %s.%s (%s)\n", t.Name(), c.Name, c.Method)
			} else {
				fmt.Fprintf(&list, "- %s.%s\n", t.Name(), c.Name)
			}
		}
	}

	routerPrompt := fmt.Sprintf(
		"Select only the relevant capabilities for this user instruction.\nInstruction: %s\n\nCapabilities:\n%s\nRespond with a JSON array of strings only (e.g. [\"shopee.get_order_list\", \"postgres.execute\"]).",
		instruction, list.String(),
	)

	res, err := llmClient.ChatWithUsage(ctx, routerPrompt)
	if err != nil {
		return nil, nil, fmt.Errorf("router llm: %w", err)
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function:   "llmClient.ChatWithUsage(router)",
			Input:      map[string]any{"promptChars": len(routerPrompt), "prompt": routerPrompt},
			Output:     res.Usage,
			DurationMs: res.Usage.DurationMs,
		})
	}

	raw := strings.TrimSpace(res.Content)
	if strings.HasPrefix(raw, "```") {
		if idx := strings.Index(raw, "\n"); idx != -1 {
			raw = raw[idx+1:]
		}
		raw = strings.TrimSuffix(strings.TrimSpace(raw), "```")
		raw = strings.TrimSpace(raw)
	}

	var selected []string
	if err := json.Unmarshal([]byte(raw), &selected); err != nil {
		log.Printf("filter[router]: parse failed (%v), falling back to all tools", err)
		return allTools, map[string]any{"router_llm_usage": res.Usage, "fallback": true}, nil
	}

	want := make(map[string]bool, len(selected))
	for _, s := range selected {
		want[strings.ToLower(strings.TrimSpace(s))] = true
	}

	out := make([]tools.Tools, 0, len(allTools))
	for _, t := range allTools {
		var kept []tools.CapabilitySpec
		for _, c := range t.Describe() {
			key := strings.ToLower(t.Name() + "." + c.Name)
			if want[key] || want[strings.ToLower(c.Name)] {
				kept = append(kept, c)
			}
		}
		if len(kept) == 0 {
			log.Printf("filter[router]: tool=%s skipped (0 selected)", t.Name())
			continue
		}
		log.Printf("filter[router]: tool=%s kept=%d/%d", t.Name(), len(kept), len(t.Describe()))
		out = append(out, &filteredTool{base: t, caps: kept, schema: extractSchemaSuffix(t)})
	}
	if len(out) == 0 {
		out = allTools
	}
	return out, map[string]any{"router_llm_usage": res.Usage}, nil
}

var capabilityDeps = map[string][]string{
	"update_stock":     {"get_item_list", "get_model_list"},
	"update_price":     {"get_item_list", "get_model_list"},
	"update_item":      {"get_item_list", "get_item_base_info"},
	"get_order_detail": {"get_order_list"},
	"ship_order":       {"get_order_list", "get_tracking_number"},
	"execute":          {"inspect_database", "query"},
	"insert":           {"inspect_database", "query"},
	"update":           {"inspect_database", "query"},
	"delete":           {"inspect_database", "query"},
}

func expandDependencies(allTools []tools.Tools, filtered []tools.Tools, trace *[]DebugStep) []tools.Tools {
	tStart := time.Now()
	byToolAll := make(map[string]map[string]tools.CapabilitySpec, len(allTools))
	for _, t := range allTools {
		m := make(map[string]tools.CapabilitySpec)
		for _, c := range t.Describe() {
			m[c.Name] = c
		}
		byToolAll[t.Name()] = m
	}

	added := make(map[string][]string)
	out := make([]tools.Tools, 0, len(filtered))
	for _, t := range filtered {
		caps := append([]tools.CapabilitySpec(nil), t.Describe()...)
		have := make(map[string]bool, len(caps))
		for _, c := range caps {
			have[c.Name] = true
		}
		allMap := byToolAll[t.Name()]
		for _, c := range t.Describe() {
			for _, dep := range capabilityDeps[c.Name] {
				if !have[dep] {
					if spec, ok := allMap[dep]; ok {
						caps = append(caps, spec)
						have[dep] = true
						added[t.Name()] = append(added[t.Name()], dep)
					}
				}
			}
		}
		out = append(out, &filteredTool{base: t, caps: caps, schema: extractSchemaSuffix(t)})
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function:   "expandDependencies",
			Input:      map[string]any{"rules": len(capabilityDeps)},
			Output:     map[string]any{"addedDependencies": added},
			DurationMs: time.Since(tStart).Milliseconds(),
		})
	}
	return out
}
