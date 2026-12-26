"use client";

import { useState } from "react";
import Link from "next/link";

const AVAILABLE_TOOLS = [
  { id: "shopee", name: "Shopee" },
  { id: "postgres", name: "PostgreSQL" },
  { id: "slack", name: "Slack" },
  { id: "notion", name: "Notion" },
];

const METHODS = [
  { id: "none", label: "Baseline (None)" },
  { id: "bm25", label: "BM25" },
  { id: "embedding", label: "Embedding" },
  { id: "router", label: "LLM Router" },
  { id: "hybrid", label: "Hybrid (BM25+Router)" },
  { id: "bm25_deps", label: "BM25 + Deps" },
] as const;

interface LLMUsage {
  model: string;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  duration_ms: number;
}

interface RecommendationOption {
  id: string;
  title: string;
  description: string;
  user_friendly?: {
    title: string;
    explanation: string;
  };
}

interface DebugStep {
  function: string;
  input: unknown;
  output: unknown;
  duration_ms: number;
}

interface RecommendationResult {
  recommended_option_id: string;
  recommendation_reason: string;
  options: RecommendationOption[];
  llm_usage?: LLMUsage;
  prompt?: string;
  debug?: DebugStep[];
}

export default function ComparePage() {
  const [instruction, setInstruction] = useState(
    "Rekap data penjualan dari shopee ke database"
  );
  const [selectedTools, setSelectedTools] = useState<string[]>([
    "shopee",
    "postgres",
  ]);
  const [loading, setLoading] = useState(false);
  const [results, setResults] = useState<
    Record<string, { data?: RecommendationResult; error?: string }>
  >({});

  const toggleTool = (id: string) => {
    setSelectedTools((prev) =>
      prev.includes(id) ? prev.filter((t) => t !== id) : [...prev, id]
    );
  };

  const handleRunAll = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setResults({});

    const entries = await Promise.all(
      METHODS.map(async (m) => {
        try {
          const res = await fetch("/api/recommend", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              instruction,
              tools: selectedTools,
              method: m.id,
            }),
          });
          const data = await res.json();
          if (!res.ok) {
            return [m.id, { error: data.error || `HTTP ${res.status}` }] as const;
          }
          return [m.id, { data: data as RecommendationResult }] as const;
        } catch (err) {
          return [
            m.id,
            { error: err instanceof Error ? err.message : "Unknown error" },
          ] as const;
        }
      })
    );

    const next: Record<string, { data?: RecommendationResult; error?: string }> = {};
    for (const [id, val] of entries) {
      next[id] = val;
    }
    setResults(next);
    setLoading(false);
  };

  return (
    <main style={{ maxWidth: "100%", margin: "24px auto", padding: "0 24px" }}>
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 8,
        }}
      >
        <h1 style={{ fontSize: 28, fontWeight: 700, margin: 0 }}>
          Filter Method Comparison
        </h1>
        <Link
          href="/"
          style={{ fontSize: 14, color: "#2563eb", textDecoration: "none" }}
        >
          ← Back to Simulator
        </Link>
      </div>
      <p style={{ color: "#4b5563", marginBottom: 24 }}>
        Run all four tool-filtering methods together and compare token usage,
        duration, and recommendations.
      </p>

      <form
        onSubmit={handleRunAll}
        style={{
          background: "#fff",
          border: "1px solid #e5e7eb",
          borderRadius: 12,
          padding: 20,
          marginBottom: 24,
        }}
      >
        <label
          htmlFor="instruction"
          style={{ display: "block", fontWeight: 600, marginBottom: 8 }}
        >
          Task Instruction
        </label>
        <textarea
          id="instruction"
          value={instruction}
          onChange={(e) => setInstruction(e.target.value)}
          rows={3}
          style={{
            width: "100%",
            padding: 12,
            borderRadius: 8,
            border: "1px solid #d1d5db",
            fontSize: 15,
            fontFamily: "inherit",
            boxSizing: "border-box",
            marginBottom: 16,
          }}
        />

        <div style={{ display: "flex", gap: 10, marginBottom: 16 }}>
          {AVAILABLE_TOOLS.map((t) => {
            const checked = selectedTools.includes(t.id);
            return (
              <label
                key={t.id}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: 6,
                  padding: "6px 12px",
                  borderRadius: 8,
                  border: checked ? "1.5px solid #2563eb" : "1px solid #d1d5db",
                  background: checked ? "#eff6ff" : "#fff",
                  cursor: "pointer",
                  fontSize: 14,
                  fontWeight: 600,
                }}
              >
                <input
                  type="checkbox"
                  checked={checked}
                  onChange={() => toggleTool(t.id)}
                />
                {t.name}
              </label>
            );
          })}
        </div>

        <button
          type="submit"
          disabled={loading || !instruction.trim() || selectedTools.length === 0}
          style={{
            background: "#2563eb",
            color: "#fff",
            border: "none",
            padding: "10px 20px",
            borderRadius: 8,
            fontSize: 15,
            fontWeight: 600,
            cursor: loading ? "not-allowed" : "pointer",
            opacity: loading || selectedTools.length === 0 ? 0.6 : 1,
          }}
        >
          {loading ? "Running all 4 methods..." : "Run All Methods"}
        </button>
      </form>

      {Object.keys(results).length > 0 && (
        <div
          style={{
            display: "flex",
            gap: 16,
            overflowX: "auto",
            paddingBottom: 12,
            alignItems: "flex-start",
          }}
        >
          {METHODS.map((m) => {
            const entry = results[m.id];
            const llmSpans =
              entry?.data?.debug?.filter(
                (s) =>
                  s.output &&
                  typeof (s.output as Partial<LLMUsage>).total_tokens === "number"
              ) ?? [];
            const usage: LLMUsage | undefined =
              llmSpans.length > 0
                ? llmSpans.reduce<LLMUsage>(
                    (acc, s) => {
                      const u = s.output as LLMUsage;
                      return {
                        model: u.model || acc.model,
                        prompt_tokens: acc.prompt_tokens + (u.prompt_tokens || 0),
                        completion_tokens:
                          acc.completion_tokens + (u.completion_tokens || 0),
                        total_tokens: acc.total_tokens + (u.total_tokens || 0),
                        duration_ms: acc.duration_ms + (u.duration_ms || 0),
                      };
                    },
                    {
                      model: "",
                      prompt_tokens: 0,
                      completion_tokens: 0,
                      total_tokens: 0,
                      duration_ms: 0,
                    }
                  )
                : entry?.data?.llm_usage;
            return (
              <div
                key={m.id}
                style={{
                  flex: "0 0 340px",
                  background: "#fff",
                  border: "1px solid #e5e7eb",
                  borderRadius: 12,
                  padding: 16,
                }}
              >
                <div style={{ fontWeight: 700, fontSize: 16, marginBottom: 8 }}>
                  {m.label}
                </div>
                {entry?.error ? (
                  <p style={{ color: "#dc2626", fontSize: 13 }}>{entry.error}</p>
                ) : (
                  <>
                    <div
                      style={{
                        background: "#f9fafb",
                        border: "1px solid #e5e7eb",
                        borderRadius: 8,
                        padding: 10,
                        fontSize: 12,
                        color: "#374151",
                        marginBottom: 12,
                        display: "grid",
                        gap: 4,
                      }}
                    >
                      <div>Prompt: <strong>{usage?.prompt_tokens ?? "-"}</strong></div>
                      <div>Completion: <strong>{usage?.completion_tokens ?? "-"}</strong></div>
                      <div>Total: <strong>{usage?.total_tokens ?? "-"}</strong></div>
                      <div>Duration: <strong>{usage ? `${usage.duration_ms} ms` : "-"}</strong></div>
                    </div>
                    <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 6 }}>
                      Recommended: {entry?.data?.recommended_option_id}
                    </div>
                    {(() => {
                      const filterStep = entry?.data?.debug?.find((s) =>
                        s.function.startsWith("FilterTools")
                      );
                      const kept = (
                        filterStep?.output as
                          | { keptCapabilities?: Record<string, string[]> }
                          | undefined
                      )?.keptCapabilities;
                      if (!kept) return null;
                      return (
                        <div style={{ marginBottom: 10 }}>
                          <div style={{ fontSize: 12, fontWeight: 600, color: "#374151", marginBottom: 4 }}>
                            Selected Capabilities:
                          </div>
                          {Object.entries(kept).map(([tool, caps]) => (
                            <div key={tool} style={{ fontSize: 11, color: "#4b5563", marginBottom: 4 }}>
                              <strong>{tool} ({caps.length}):</strong>{" "}
                              {caps.join(", ")}
                            </div>
                          ))}
                        </div>
                      );
                    })()}
                    <ul style={{ margin: 0, paddingLeft: 18, fontSize: 13, color: "#4b5563" }}>
                      {entry?.data?.options?.map((o) => (
                        <li key={o.id} style={{ marginBottom: 4 }}>
                          {o.user_friendly?.title || o.title}
                        </li>
                      ))}
                    </ul>
                    {entry?.data?.debug && entry.data.debug.length > 0 && (
                      <details style={{ marginTop: 12 }}>
                        <summary
                          style={{
                            fontSize: 12,
                            fontWeight: 600,
                            color: "#2563eb",
                            cursor: "pointer",
                          }}
                        >
                          Debug Trace ({entry.data.debug.length} steps)
                        </summary>
                        <div style={{ display: "grid", gap: 8, marginTop: 8 }}>
                          {(() => {
                            const totalMs =
                              entry.data!.debug!.reduce(
                                (sum, s) => sum + s.duration_ms,
                                0
                              ) || 1;
                            let offsetMs = 0;
                            return entry.data!.debug!.map((step, idx) => {
                              const leftPct = (offsetMs / totalMs) * 100;
                              const widthPct = Math.max(
                                3,
                                (step.duration_ms / totalMs) * 100
                              );
                              offsetMs += step.duration_ms;
                              return (
                                <div
                                  key={idx}
                                  style={{
                                    background: "#f3f4f6",
                                    borderRadius: 6,
                                    padding: 8,
                                    fontSize: 11,
                                  }}
                                >
                                  <div
                                    style={{
                                      display: "flex",
                                      justifyContent: "space-between",
                                      fontWeight: 700,
                                      color: "#111827",
                                      marginBottom: 4,
                                    }}
                                  >
                                    <span>
                                      {idx + 1}. {step.function}
                                    </span>
                                    <span>{step.duration_ms} ms</span>
                                  </div>
                                  {(() => {
                                    const out = step.output as Partial<LLMUsage> | null;
                                    if (!out || typeof out.total_tokens !== "number") return null;
                                    return (
                                      <div style={{ fontSize: 10, color: "#1d4ed8", marginBottom: 4 }}>
                                        {out.model} · {out.prompt_tokens} in / {out.completion_tokens} out ({out.total_tokens} total)
                                      </div>
                                    );
                                  })()}
                                  <div
                                    style={{
                                      height: 6,
                                      background: "#e5e7eb",
                                      borderRadius: 999,
                                      overflow: "hidden",
                                      position: "relative",
                                      marginBottom: 6,
                                    }}
                                  >
                                    <div
                                      style={{
                                        position: "absolute",
                                        left: `${leftPct}%`,
                                        width: `${Math.min(100 - leftPct, widthPct)}%`,
                                        height: "100%",
                                        background: "#2563eb",
                                        borderRadius: 999,
                                      }}
                                    />
                                  </div>
                                  <details>
                                    <summary style={{ cursor: "pointer", color: "#4b5563" }}>
                                      Input / Output
                                    </summary>
                                    <div style={{ color: "#4b5563", marginTop: 4 }}>
                                      <strong>Input:</strong>{" "}
                                      <code>{JSON.stringify(step.input)}</code>
                                    </div>
                                    <div
                                      style={{
                                        color: "#4b5563",
                                        marginTop: 2,
                                        wordBreak: "break-word",
                                      }}
                                    >
                                      <strong>Output:</strong>{" "}
                                      <code>{JSON.stringify(step.output)}</code>
                                    </div>
                                  </details>
                                  {(() => {
                                    const inp = step.input as { prompt?: string } | null;
                                    if (!inp?.prompt) return null;
                                    return (
                                      <details style={{ marginTop: 4 }}>
                                        <summary
                                          style={{
                                            cursor: "pointer",
                                            color: "#2563eb",
                                            fontWeight: 600,
                                          }}
                                        >
                                          Prompt ({inp.prompt.length} chars)
                                        </summary>
                                        <pre
                                          style={{
                                            marginTop: 6,
                                            background: "#111827",
                                            color: "#f9fafb",
                                            borderRadius: 6,
                                            padding: 8,
                                            fontSize: 10,
                                            whiteSpace: "pre-wrap",
                                            wordBreak: "break-word",
                                            maxHeight: 260,
                                            overflowY: "auto",
                                          }}
                                        >
                                          {inp.prompt}
                                        </pre>
                                      </details>
                                    );
                                  })()}
                                </div>
                              );
                            });
                          })()}
                        </div>
                      </details>
                    )}
                  </>
                )}
              </div>
            );
          })}
        </div>
      )}
    </main>
  );
}
