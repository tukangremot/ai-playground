package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"task-recommendation/recommendation"
)

func main() {
	recommendation.LoadEnv(".env")

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/recommend", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Instruction string   `json:"instruction"`
			Tools       []string `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Instruction) == "" {
			http.Error(w, `{"error":"instruction is required"}`, http.StatusBadRequest)
			return
		}

		res, err := recommendation.RecommendWithUsage(r.Context(), body.Instruction, body.Tools)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		var payload map[string]any
		if err := json.Unmarshal([]byte(res.Content), &payload); err != nil {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(res.Content))
			return
		}
		payload["llm_usage"] = res.Usage
		payload["prompt"] = res.Prompt

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	})

	addr := ":8080"
	fmt.Printf("apps/api listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Printf("server error: %v\n", err)
	}
}
