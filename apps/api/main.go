package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"task-recommendation/eval"
	"task-recommendation/recommendation"
)

func main() {
	recommendation.LoadEnv(".env")

	handleRecommend := func(method recommendation.FilterMethod) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Instruction string   `json:"instruction"`
				Tools       []string `json:"tools"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Instruction) == "" {
				http.Error(w, `{"error":"instruction is required"}`, http.StatusBadRequest)
				return
			}

			res, err := recommendation.RecommendWithMethod(r.Context(), body.Instruction, body.Tools, method)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}

			tUnmarshal := time.Now()
			var payload map[string]any
			if err := json.Unmarshal([]byte(res.Content), &payload); err != nil {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(res.Content))
				return
			}
			res.Debug = append(res.Debug, recommendation.DebugStep{
				Function:   "api.unmarshalResponse",
				Input:      map[string]any{"bytes": len(res.Content)},
				Output:     map[string]any{"keys": len(payload)},
				DurationMs: time.Since(tUnmarshal).Milliseconds(),
			})
			payload["llm_usage"] = res.Usage
			payload["prompt"] = res.Prompt
			payload["filter_method"] = method
			payload["debug"] = res.Debug

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(payload)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/recommend", handleRecommend(recommendation.FilterNone))
	mux.HandleFunc("POST /api/recommend/bm25", handleRecommend(recommendation.FilterBM25))
	mux.HandleFunc("POST /api/recommend/embedding", handleRecommend(recommendation.FilterEmbedding))
	mux.HandleFunc("POST /api/recommend/router", handleRecommend(recommendation.FilterRouter))
	mux.HandleFunc("POST /api/recommend/hybrid", handleRecommend(recommendation.FilterHybrid))
	mux.HandleFunc("POST /api/recommend/bm25_deps", handleRecommend(recommendation.FilterBM25Deps))

	mux.HandleFunc("GET /api/benchmarks", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(eval.DefaultBenchmarks())
	})

	mux.HandleFunc("POST /api/evaluate", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			BenchmarkID          string   `json:"benchmark_id"`
			SelectedCapabilities []string `json:"selected_capabilities"`
			TotalTokens          int      `json:"total_tokens"`
			DurationMs           int64    `json:"duration_ms"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.BenchmarkID == "" {
			http.Error(w, `{"error":"benchmark_id is required"}`, http.StatusBadRequest)
			return
		}
		for _, tc := range eval.DefaultBenchmarks() {
			if tc.ID == body.BenchmarkID {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(eval.Evaluate(body.SelectedCapabilities, tc, body.TotalTokens, body.DurationMs))
				return
			}
		}
		http.Error(w, `{"error":"benchmark not found"}`, http.StatusNotFound)
	})

	addr := ":8080"
	fmt.Printf("apps/api listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Printf("server error: %v\n", err)
	}
}
