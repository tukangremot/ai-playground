package recommendation

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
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
	FilterNone                 FilterMethod = "none"
	FilterBM25                 FilterMethod = "bm25"
	FilterBM25Translated       FilterMethod = "bm25_translated"
	FilterBM25Enriched         FilterMethod = "bm25_enriched"
	FilterBM25QE               FilterMethod = "bm25_qe"
	FilterBM25EnrichedRouter   FilterMethod = "bm25_enriched_router"
	FilterBM25EmbedUnionRouter FilterMethod = "bm25_embed_union_router"
	FilterEmbedding            FilterMethod = "embedding"
	FilterRouter               FilterMethod = "router"
	FilterHybrid               FilterMethod = "hybrid"
	FilterBM25Deps             FilterMethod = "bm25_deps"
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
	case FilterBM25Translated:
		enInstruction := translateToEnglish(ctx, llmClient, instruction, trace)
		return filterToolsBM25(allTools, enInstruction, defaultTopK, trace), nil, nil
	case FilterBM25Enriched:
		return filterToolsBM25WithConfig(allTools, instruction, bm25Config{
			topK:        defaultTopK,
			useEnriched: true,
			minScore:    0,
		}, trace), nil, nil
	case FilterBM25QE:
		return filterToolsBM25WithConfig(allTools, instruction, bm25Config{
			topK:              defaultTopK,
			useEnriched:       true,
			useQueryExpansion: true,
			minScore:          0,
		}, trace), nil, nil
	case FilterBM25EnrichedRouter:
		narrowed := filterToolsBM25WithConfig(allTools, instruction, bm25Config{
			topK:              10,
			useEnriched:       true,
			useQueryExpansion: true,
			minScore:          0,
		}, trace)
		return filterToolsRouter(ctx, narrowed, instruction, llmClient, trace)
	case FilterBM25EmbedUnionRouter:
		bm25Cands := filterToolsBM25WithConfig(allTools, instruction, bm25Config{
			topK:              8,
			useEnriched:       true,
			useQueryExpansion: true,
			minScore:          0,
		}, trace)
		embedCands, err := filterToolsEmbedding(ctx, allTools, instruction, 8, llmClient, trace)
		if err != nil {
			return nil, nil, err
		}
		unionCands := unionTools(bm25Cands, embedCands, trace)
		return filterToolsRouter(ctx, unionCands, instruction, llmClient, trace)
	case FilterEmbedding:
		res, err := filterToolsEmbedding(ctx, allTools, instruction, defaultTopK, llmClient, trace)
		return res, nil, err
	case FilterRouter:
		return filterToolsRouter(ctx, allTools, instruction, llmClient, trace)
	case FilterHybrid:
		enInstruction := translateToEnglish(ctx, llmClient, instruction, trace)
		narrowed := filterToolsBM25WithConfig(allTools, enInstruction, bm25Config{
			topK:        10,
			useEnriched: true,
			minScore:    0,
		}, trace)
		return filterToolsRouter(ctx, narrowed, instruction, llmClient, trace)
	case FilterBM25Deps:
		enInstruction := translateToEnglish(ctx, llmClient, instruction, trace)
		bm25Tools := filterToolsBM25(allTools, enInstruction, defaultTopK, trace)
		return expandDependencies(allTools, bm25Tools, trace), nil, nil
	default:
		return nil, nil, fmt.Errorf("unknown filter method: %s", method)
	}
}

func translatePromptPath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "prompt/02-translate-to-english.txt"
	}
	return filepath.Join(filepath.Dir(file), "..", "prompt", "02-translate-to-english.txt")
}

func translateToEnglish(ctx context.Context, llmClient llm.Client, instruction string, trace *[]DebugStep) string {
	if llmClient == nil || strings.TrimSpace(instruction) == "" {
		return instruction
	}
	tmpl, err := os.ReadFile(translatePromptPath())
	var prompt string
	if err != nil {
		log.Printf("filter[bm25]: read translate prompt failed (%v), using inline fallback", err)
		prompt = fmt.Sprintf("Translate the following user instruction into concise, clear English for keyword matching. Return ONLY the translated English text, nothing else:\n\n%s", instruction)
	} else {
		prompt = strings.ReplaceAll(string(tmpl), "{{USER_INSTRUCTION}}", instruction)
	}
	res, err := llmClient.ChatWithUsage(ctx, prompt)
	if err != nil {
		log.Printf("filter[bm25]: translate failed (%v), using original instruction", err)
		return instruction
	}
	translated := strings.TrimSpace(res.Content)
	if translated == "" {
		translated = instruction
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function:   "llmClient.ChatWithUsage(translate)",
			Input:      map[string]any{"instruction": instruction, "translated": translated, "prompt": prompt},
			Output:     res.Usage,
			DurationMs: res.Usage.DurationMs,
		})
	}
	return translated
}

var synonymMap = map[string][]string{
	"penjualan":  {"order", "orders", "sales", "item"},
	"pesanan":    {"order", "orders", "unpaid", "ship", "tracking"},
	"order":      {"order", "orders", "escrow"},
	"unpaid":     {"order", "orders", "escrow"},
	"bayar":      {"order", "escrow", "payment"},
	"pembayaran": {"order", "escrow", "payment"},
	"stok":       {"stock", "item", "model"},
	"harga":      {"price", "discount", "voucher"},
	"produk":     {"item", "product", "category", "model"},
	"barang":     {"item", "product", "return"},
	"diskon":     {"discount", "voucher", "price"},
	"kirim":      {"ship", "tracking", "logistics"},
	"pengiriman": {"ship", "tracking", "logistics"},
	"retur":      {"return", "dispute"},
	"chat":       {"conversation", "message"},
	"pesan":      {"conversation", "message"},
	"database":   {"query", "execute", "inspect_database"},
	"postgres":   {"query", "execute", "inspect_database"},
	"tabel":      {"query", "execute", "inspect_database"},
	"simpan":     {"execute", "insert", "update"},
	"log":        {"execute", "insert", "query"},
	"rekap":      {"order", "query", "execute"},
	"cek":        {"get", "list", "query", "inspect_database"},
	"check":      {"get", "list", "query", "inspect_database"},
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

type bm25Config struct {
	topK              int
	useEnriched       bool
	useQueryExpansion bool
	minScore          float64
}

var queryExpansionMap = map[string][]string{
	"penjualan":  {"sales", "orders", "order_list", "order_detail", "revenue", "escrow"},
	"pesanan":    {"orders", "order_list", "order_detail", "transactions"},
	"transaksi":  {"transactions", "orders", "escrow", "payment"},
	"penghasilan": {"escrow", "revenue", "income", "fees"},
	"pendapatan": {"escrow", "revenue", "income", "fees"},
	"pembayaran": {"payment", "escrow", "transactions"},
	"rekap":        {"retrieve", "fetch", "list", "reporting"},
	"sinkron":      {"sync", "upsert", "on_conflict"},
	"sinkronisasi": {"sync", "upsert", "on_conflict"},
	"duplikat":   {"upsert", "on_conflict", "deduplicate"},
	"duplicates": {"upsert", "on_conflict", "deduplicate"},
	"produk":     {"item_list", "item_base_info", "products", "catalog"},
	"stok":       {"stock", "inventory", "update_stock"},
	"sales":      {"orders", "order_list", "order_detail", "escrow", "revenue"},
	"order":      {"order_list", "order_detail", "transactions"},
	"orders":     {"order_list", "order_detail", "transactions"},
	"payment":    {"escrow", "get_escrow_detail", "fees"},
	"escrow":     {"get_escrow_detail", "payment", "fees", "revenue"},
	"warehouse":    {"postgres", "query"},
	"database":     {"postgres", "query", "inspect_database"},
	"report":     {"query", "send_message", "reporting"},
	"laporan":    {"query", "send_message", "reporting"},
}

func expandQuery(instruction string) string {
	replacer := strings.NewReplacer("_", " ", "-", " ", ".", " ", ",", " ", ":", " ", "(", " ", ")", " ", "/", " ")
	cleaned := replacer.Replace(strings.ToLower(instruction))
	words := strings.Fields(cleaned)
	seen := make(map[string]bool, len(words))
	var extras []string
	for _, w := range words {
		seen[w] = true
	}
	for _, w := range words {
		if exps, ok := queryExpansionMap[w]; ok {
			for _, e := range exps {
				if !seen[e] {
					seen[e] = true
					extras = append(extras, e)
				}
			}
		}
	}
	if len(extras) == 0 {
		return instruction
	}
	return instruction + " " + strings.Join(extras, " ")
}

func capabilityDocEnriched(toolName string, cap tools.CapabilitySpec) string {
	parts := []string{toolName, cap.Name}
	if cap.Description != "" {
		parts = append(parts, cap.Description)
	}
	if len(cap.Tags) > 0 {
		parts = append(parts, strings.Join(cap.Tags, " "))
	}
	return strings.Join(parts, " ")
}

func filterToolsBM25WithConfig(allTools []tools.Tools, instruction string, cfg bm25Config, trace *[]DebugStep) []tools.Tools {
	tTok := time.Now()
	effectiveQuery := instruction
	if cfg.useQueryExpansion {
		effectiveQuery = expandQuery(instruction)
	}
	queryTokens := tokenize(effectiveQuery)
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function: "tokenize_enriched",
			Input: map[string]any{
				"original_query":    instruction,
				"normalized_query":  strings.ToLower(strings.TrimSpace(instruction)),
				"expanded_query":    effectiveQuery,
				"use_enriched":      cfg.useEnriched,
				"use_qe":            cfg.useQueryExpansion,
			},
			Output:     map[string]any{"tokens": queryTokens},
			DurationMs: time.Since(tTok).Milliseconds(),
		})
	}
	if len(queryTokens) == 0 {
		return allTools
	}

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
			docText := capabilityDoc(t.Name(), c)
			if cfg.useEnriched {
				docText = capabilityDocEnriched(t.Name(), c)
			}
			toks := tokenize(docText)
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
	scoreDebug := make(map[string]float64)
	zeroFiltered := 0
	for ti, t := range allTools {
		scored := byTool[ti]
		sort.SliceStable(scored, func(i, j int) bool {
			return scored[i].score > scored[j].score
		})
		var kept []tools.CapabilitySpec
		for _, s := range scored {
			if s.score <= cfg.minScore {
				zeroFiltered++
				continue
			}
			kept = append(kept, s.cap)
			scoreDebug[t.Name()+"."+s.cap.Name] = math.Round(s.score*1000) / 1000
			if cfg.topK > 0 && len(kept) >= cfg.topK {
				break
			}
		}
		if len(kept) == 0 {
			continue
		}
		out = append(out, &filteredTool{base: t, caps: kept, schema: extractSchemaSuffix(t)})
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function: "filterToolsBM25WithConfig",
			Input:    map[string]any{"top_k": cfg.topK, "min_score": cfg.minScore},
			Output: map[string]any{
				"candidate_scores":        scoreDebug,
				"filtered_out_zero_score": zeroFiltered,
				"no_match":                len(out) == 0,
			},
		})
	}
	return out
}

func unionTools(a, b []tools.Tools, trace *[]DebugStep) []tools.Tools {
	byName := make(map[string][]tools.CapabilitySpec)
	baseTool := make(map[string]tools.Tools)
	sources := make(map[string]string)

	addList := func(list []tools.Tools, src string) {
		for _, t := range list {
			baseTool[t.Name()] = t
			existing := make(map[string]bool)
			for _, c := range byName[t.Name()] {
				existing[c.Name] = true
			}
			for _, c := range t.Describe() {
				key := t.Name() + "." + c.Name
				if prev, ok := sources[key]; ok && prev != src {
					sources[key] = "both"
				} else if !ok {
					sources[key] = src
				}
				if !existing[c.Name] {
					existing[c.Name] = true
					byName[t.Name()] = append(byName[t.Name()], c)
				}
			}
		}
	}

	addList(a, "bm25")
	addList(b, "embedding")

	out := make([]tools.Tools, 0, len(byName))
	for name, caps := range byName {
		out = append(out, &filteredTool{base: baseTool[name], caps: caps, schema: extractSchemaSuffix(baseTool[name])})
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function: "unionTools",
			Output:   map[string]any{"candidate_sources": sources},
		})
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
	var routerSelected, routerRejected []string
	for _, t := range allTools {
		var kept []tools.CapabilitySpec
		for _, c := range t.Describe() {
			key := strings.ToLower(t.Name() + "." + c.Name)
			if want[key] || want[strings.ToLower(c.Name)] {
				kept = append(kept, c)
				routerSelected = append(routerSelected, t.Name()+"."+c.Name)
			} else {
				routerRejected = append(routerRejected, t.Name()+"."+c.Name)
			}
		}
		if len(kept) == 0 {
			log.Printf("filter[router]: tool=%s skipped (0 selected)", t.Name())
			continue
		}
		log.Printf("filter[router]: tool=%s kept=%d/%d", t.Name(), len(kept), len(t.Describe()))
		out = append(out, &filteredTool{base: t, caps: kept, schema: extractSchemaSuffix(t)})
	}
	if trace != nil {
		*trace = append(*trace, DebugStep{
			Function: "filterToolsRouter.selection",
			Output: map[string]any{
				"router_selected": routerSelected,
				"router_rejected": routerRejected,
				"no_match":        len(out) == 0,
			},
		})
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
