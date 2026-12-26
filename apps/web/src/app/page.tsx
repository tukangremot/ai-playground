"use client";

import { useState } from "react";

interface ToolOption {
  id: string;
  name: string;
  description: string;
  capabilities: string[];
}

const AVAILABLE_TOOLS: ToolOption[] = [
  {
    id: "shopee",
    name: "Shopee",
    description: "Orders, products, stock, price, escrow, logistics, returns & chat",
    capabilities: [
      "get_order_list",
      "get_order_detail",
      "get_item_list",
      "get_item_base_info",
      "get_shop_info",
      "get_escrow_detail",
      "get_tracking_number",
      "get_return_list",
      "add_item",
      "update_item",
      "update_stock",
      "update_price",
      "ship_order",
    ],
  },
  {
    id: "postgres",
    name: "PostgreSQL",
    description: "Inspect schemas/tables/columns, run SELECT queries, and execute INSERT/UPDATE/DDL",
    capabilities: ["inspect_database", "query", "execute", "upsert"],
  },
  {
    id: "slack",
    name: "Slack",
    description: "List channels and send messages to Slack",
    capabilities: ["list_channels", "send_message"],
  },
  {
    id: "notion",
    name: "Notion",
    description: "Search workspace, query databases, and create pages",
    capabilities: ["search", "query_database", "create_page"],
  },
];

interface RequiredTool {
  tool: string;
  capability: string;
  input_mapping?: string[];
  output_fields?: string[];
}

interface RecommendationOption {
  id: string;
  user_friendly?: {
    title: string;
    explanation: string;
    steps?: string[];
  };
  title: string;
  description: string;
  required_tools?: RequiredTool[];
  missing_inputs?: string[];
  enriched_prompt?: string;
}

interface LLMUsage {
  model: string;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  duration_ms: number;
}

interface RecommendationResult {
  task_id: string;
  user_instruction: string;
  recommended_option_id: string;
  recommendation_reason: string;
  options: RecommendationOption[];
  llm_usage?: LLMUsage;
  prompt?: string;
  filter_method?: string;
}

const FILTER_METHODS = [
  { id: "none", label: "Baseline (None)" },
  { id: "bm25", label: "BM25" },
  { id: "embedding", label: "Embedding" },
  { id: "router", label: "LLM Router" },
] as const;

export default function HomePage() {
  const [instruction, setInstruction] = useState(
    "Rekap data penjualan dari shopee ke database"
  );
  const [selectedTools, setSelectedTools] = useState<string[]>(["shopee", "postgres"]);
  const [selectedMethod, setSelectedMethod] = useState<string>("all");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<RecommendationResult | null>(null);
  const [comparison, setComparison] = useState<
    Record<string, { data?: RecommendationResult; error?: string }>
  >({});
  const [expandedIds, setExpandedIds] = useState<Record<string, boolean>>({});
  const [showPrompt, setShowPrompt] = useState(false);

  const toggleExpand = (id: string) => {
    setExpandedIds((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const toggleTool = (id: string) => {
    setSelectedTools((prev) =>
      prev.includes(id) ? prev.filter((t) => t !== id) : [...prev, id]
    );
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setResult(null);
    setComparison({});
    try {
      const methodsToRun =
        selectedMethod === "all"
          ? FILTER_METHODS.map((m) => m.id)
          : [selectedMethod];

      const entries = await Promise.all(
        methodsToRun.map(async (method) => {
          try {
            const res = await fetch("/api/recommend", {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({
                instruction,
                tools: selectedTools,
                method,
              }),
            });
            const data = await res.json();
            if (!res.ok) {
              return [method, { error: data.error || `HTTP ${res.status}` }] as const;
            }
            return [method, { data: data as RecommendationResult }] as const;
          } catch (err) {
            return [
              method,
              { error: err instanceof Error ? err.message : "Unknown error" },
            ] as const;
          }
        })
      );

      const nextComp: Record<string, { data?: RecommendationResult; error?: string }> = {};
      for (const [m, val] of entries) {
        nextComp[m] = val;
      }
      setComparison(nextComp);

      const firstSuccess =
        methodsToRun.map((m) => nextComp[m]?.data).find(Boolean) ?? null;
      setResult(firstSuccess);
      if (!firstSuccess) {
        const firstErr = methodsToRun.map((m) => nextComp[m]?.error).find(Boolean);
        if (firstErr) setError(firstErr);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unknown error");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main style={{ maxWidth: 820, margin: "40px auto", padding: "0 20px" }}>
      <h1 style={{ fontSize: 28, fontWeight: 700, marginBottom: 8 }}>
        Task Recommendation Simulator
      </h1>
      <p style={{ color: "#4b5563", marginBottom: 24 }}>
        Enter a task instruction and select available tools to generate task
        recommendations.
      </p>

      <form
        onSubmit={handleSubmit}
        style={{
          background: "#fff",
          padding: 24,
          borderRadius: 12,
          border: "1px solid #e5e7eb",
          marginBottom: 24,
        }}
      >
        <div style={{ marginBottom: 20 }}>
          <label
            htmlFor="instruction"
            style={{ display: "block", fontWeight: 600, marginBottom: 8 }}
          >
            Task Instruction
          </label>
          <textarea
            id="instruction"
            rows={3}
            value={instruction}
            onChange={(e) => setInstruction(e.target.value)}
            placeholder="Example: Summarize Shopee sales data into the database"
            style={{
              width: "100%",
              padding: 12,
              borderRadius: 8,
              border: "1px solid #d1d5db",
              fontSize: 15,
            }}
          />
        </div>

        <div style={{ marginBottom: 20 }}>
          <span style={{ display: "block", fontWeight: 600, marginBottom: 8 }}>
            Available Tools
          </span>
          <div style={{ display: "grid", gap: 10 }}>
            {AVAILABLE_TOOLS.map((tool) => {
              const checked = selectedTools.includes(tool.id);
              return (
                <label
                  key={tool.id}
                  style={{
                    display: "flex",
                    alignItems: "flex-start",
                    gap: 12,
                    padding: 12,
                    borderRadius: 8,
                    border: checked
                      ? "1px solid #2563eb"
                      : "1px solid #e5e7eb",
                    background: checked ? "#eff6ff" : "#fff",
                    cursor: "pointer",
                  }}
                >
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={() => toggleTool(tool.id)}
                    style={{ marginTop: 4 }}
                  />
                  <div>
                    <div style={{ fontWeight: 600 }}>{tool.name}</div>
                    <div style={{ fontSize: 13, color: "#4b5563" }}>
                      {tool.description}
                    </div>
                  </div>
                </label>
              );
            })}
          </div>
        </div>

        <div style={{ marginBottom: 16 }}>
          <label
            style={{
              display: "block",
              fontWeight: 600,
              marginBottom: 8,
              fontSize: 14,
            }}
          >
            Filter Method
          </label>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
            <button
              type="button"
              onClick={() => setSelectedMethod("all")}
              style={{
                padding: "6px 12px",
                borderRadius: 8,
                border:
                  selectedMethod === "all"
                    ? "1.5px solid #2563eb"
                    : "1px solid #d1d5db",
                background: selectedMethod === "all" ? "#eff6ff" : "#fff",
                color: selectedMethod === "all" ? "#1d4ed8" : "#374151",
                fontSize: 13,
                fontWeight: 600,
                cursor: "pointer",
              }}
            >
              Compare All (4)
            </button>
            {FILTER_METHODS.map((m) => (
              <button
                key={m.id}
                type="button"
                onClick={() => setSelectedMethod(m.id)}
                style={{
                  padding: "6px 12px",
                  borderRadius: 8,
                  border:
                    selectedMethod === m.id
                      ? "1.5px solid #2563eb"
                      : "1px solid #d1d5db",
                  background: selectedMethod === m.id ? "#eff6ff" : "#fff",
                  color: selectedMethod === m.id ? "#1d4ed8" : "#374151",
                  fontSize: 13,
                  fontWeight: 600,
                  cursor: "pointer",
                }}
              >
                {m.label}
              </button>
            ))}
          </div>
        </div>

        <button
          type="submit"
          disabled={loading || selectedTools.length === 0}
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
          {loading ? "Generating..." : "Generate Task Recommendation"}
        </button>

        {error && (
          <p style={{ color: "#dc2626", marginTop: 12, fontSize: 14 }}>
            {error}
          </p>
        )}
      </form>

      {Object.keys(comparison).length > 0 && (
        <section
          style={{
            background: "#fff",
            border: "1px solid #e5e7eb",
            borderRadius: 12,
            padding: 16,
            marginBottom: 20,
          }}
        >
          <div style={{ fontWeight: 700, fontSize: 15, marginBottom: 10 }}>
            LLM Consumption by Process
          </div>
          <div style={{ overflowX: "auto" }}>
            <table
              style={{
                width: "100%",
                borderCollapse: "collapse",
                fontSize: 13,
              }}
            >
              <thead>
                <tr style={{ borderBottom: "1px solid #e5e7eb", textAlign: "left", color: "#4b5563" }}>
                  <th style={{ padding: "8px 10px" }}>Method</th>
                  <th style={{ padding: "8px 10px" }}>Prompt</th>
                  <th style={{ padding: "8px 10px" }}>Completion</th>
                  <th style={{ padding: "8px 10px" }}>Total</th>
                  <th style={{ padding: "8px 10px" }}>Duration</th>
                  <th style={{ padding: "8px 10px" }}>Action</th>
                </tr>
              </thead>
              <tbody>
                {FILTER_METHODS.filter((m) => comparison[m.id]).map((m) => {
                  const entry = comparison[m.id];
                  const usage = entry.data?.llm_usage;
                  const isActive = result === entry.data;
                  return (
                    <tr
                      key={m.id}
                      style={{
                        borderBottom: "1px solid #f3f4f6",
                        background: isActive ? "#eff6ff" : "transparent",
                      }}
                    >
                      <td style={{ padding: "8px 10px", fontWeight: 600 }}>{m.label}</td>
                      {entry.error ? (
                        <td colSpan={4} style={{ padding: "8px 10px", color: "#dc2626" }}>
                          {entry.error}
                        </td>
                      ) : (
                        <>
                          <td style={{ padding: "8px 10px" }}>{usage?.prompt_tokens ?? "-"}</td>
                          <td style={{ padding: "8px 10px" }}>{usage?.completion_tokens ?? "-"}</td>
                          <td style={{ padding: "8px 10px" }}>{usage?.total_tokens ?? "-"}</td>
                          <td style={{ padding: "8px 10px" }}>{usage ? `${usage.duration_ms} ms` : "-"}</td>
                        </>
                      )}
                      <td style={{ padding: "8px 10px" }}>
                        {entry.data && (
                          <button
                            type="button"
                            onClick={() => setResult(entry.data!)}
                            style={{
                              padding: "4px 10px",
                              borderRadius: 6,
                              border: "1px solid #d1d5db",
                              background: isActive ? "#2563eb" : "#fff",
                              color: isActive ? "#fff" : "#374151",
                              fontSize: 12,
                              fontWeight: 600,
                              cursor: "pointer",
                            }}
                          >
                            {isActive ? "Viewing" : "View"}
                          </button>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {result && (
        <section style={{ display: "grid", gap: 16 }}>
          {result.llm_usage && (
            <div
              style={{
                background: "#f9fafb",
                border: "1px solid #e5e7eb",
                padding: "10px 14px",
                borderRadius: 8,
                fontSize: 13,
                color: "#4b5563",
                display: "flex",
                flexWrap: "wrap",
                gap: 16,
              }}
            >
              <span>
                <strong>Model:</strong> {result.llm_usage.model}
              </span>
              <span>
                <strong>Prompt:</strong> {result.llm_usage.prompt_tokens} tokens
              </span>
              <span>
                <strong>Completion:</strong>{" "}
                {result.llm_usage.completion_tokens} tokens
              </span>
              <span>
                <strong>Total:</strong> {result.llm_usage.total_tokens} tokens
              </span>
              <span>
                <strong>Duration:</strong> {result.llm_usage.duration_ms} ms
              </span>
            </div>
          )}
          {result.prompt && (
            <div
              style={{
                background: "#fff",
                border: "1px solid #e5e7eb",
                borderRadius: 10,
                padding: 14,
              }}
            >
              <button
                type="button"
                onClick={() => setShowPrompt((prev) => !prev)}
                style={{
                  background: "#f3f4f6",
                  color: "#1f2937",
                  border: "1px solid #d1d5db",
                  padding: "6px 12px",
                  borderRadius: 6,
                  fontSize: 13,
                  fontWeight: 600,
                  cursor: "pointer",
                }}
              >
                {showPrompt ? "Hide Debug Prompt" : "Show Debug Prompt"}
              </button>
              {showPrompt && (
                <pre
                  style={{
                    marginTop: 12,
                    background: "#111827",
                    color: "#f9fafb",
                    padding: 14,
                    borderRadius: 8,
                    whiteSpace: "pre-wrap",
                    fontSize: 12,
                    lineHeight: 1.5,
                    maxHeight: 420,
                    overflowY: "auto",
                  }}
                >
                  {result.prompt}
                </pre>
              )}
            </div>
          )}

          <div
            style={{
              background: "#ecfdf5",
              border: "1px solid #a7f3d0",
              padding: 16,
              borderRadius: 10,
            }}
          >
            <div style={{ fontWeight: 600, color: "#065f46", marginBottom: 4 }}>
              Main Recommendation ({result.recommended_option_id})
            </div>
            <div style={{ fontSize: 14, color: "#047857" }}>
              {result.recommendation_reason}
            </div>
          </div>

          {result.options.map((opt) => {
            const isRecommended = opt.id === result.recommended_option_id;
            return (
              <div
                key={opt.id}
                style={{
                  background: "#fff",
                  border: isRecommended
                    ? "2px solid #2563eb"
                    : "1px solid #e5e7eb",
                  padding: 20,
                  borderRadius: 12,
                }}
              >
                <div
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                    marginBottom: 8,
                  }}
                >
                  <h2 style={{ fontSize: 18, fontWeight: 700 }}>
                    {opt.user_friendly?.title ?? opt.title}
                  </h2>
                  {isRecommended && (
                    <span
                      style={{
                        fontSize: 12,
                        fontWeight: 600,
                        background: "#dbeafe",
                        color: "#1d4ed8",
                        padding: "2px 8px",
                        borderRadius: 999,
                      }}
                    >
                      Recommended
                    </span>
                  )}
                </div>
                <p style={{ color: "#374151", marginBottom: 12 }}>
                  {opt.user_friendly?.explanation ?? opt.description}
                </p>

                {opt.user_friendly?.steps &&
                  opt.user_friendly.steps.length > 0 && (
                    <div style={{ marginBottom: 12 }}>
                      <div
                        style={{
                          fontWeight: 600,
                          fontSize: 13,
                          marginBottom: 6,
                        }}
                      >
                        How it works:
                      </div>
                      <ol
                        style={{
                          paddingLeft: 20,
                          margin: 0,
                          display: "grid",
                          gap: 4,
                          fontSize: 14,
                          color: "#374151",
                        }}
                      >
                        {opt.user_friendly.steps.map((step, idx) => (
                          <li key={idx}>{step}</li>
                        ))}
                      </ol>
                    </div>
                  )}

                {opt.missing_inputs && opt.missing_inputs.length > 0 && (
                  <div style={{ fontSize: 13, color: "#6b7280", marginBottom: 12 }}>
                    <strong>Missing inputs:</strong>{" "}
                    {opt.missing_inputs.join(", ")}
                  </div>
                )}

                <button
                  type="button"
                  onClick={() => toggleExpand(opt.id)}
                  style={{
                    background: "#f3f4f6",
                    color: "#1f2937",
                    border: "1px solid #d1d5db",
                    padding: "6px 12px",
                    borderRadius: 6,
                    fontSize: 13,
                    fontWeight: 600,
                    cursor: "pointer",
                  }}
                >
                  {expandedIds[opt.id] ? "Hide Debug" : "Show Debug"}
                </button>

                {expandedIds[opt.id] && (
                  <div
                    style={{
                      marginTop: 14,
                      paddingTop: 14,
                      borderTop: "1px solid #e5e7eb",
                      display: "grid",
                      gap: 12,
                      fontSize: 13,
                    }}
                  >

                    {opt.required_tools && opt.required_tools.length > 0 && (
                      <div>
                        <div style={{ fontWeight: 600, marginBottom: 6 }}>
                          Tools &amp; Capabilities Flow:
                        </div>
                        <div style={{ display: "grid", gap: 8 }}>
                          {opt.required_tools.map((rt, idx) => (
                            <div
                              key={`${rt.tool}-${rt.capability}-${idx}`}
                              style={{
                                background: "#f9fafb",
                                border: "1px solid #e5e7eb",
                                borderRadius: 8,
                                padding: 10,
                              }}
                            >
                              <div style={{ fontWeight: 600, color: "#111827" }}>
                                {idx + 1}. {rt.tool}.{rt.capability}
                              </div>
                              {rt.input_mapping && rt.input_mapping.length > 0 && (
                                <div style={{ color: "#4b5563", marginTop: 4 }}>
                                  <strong>Input:</strong>{" "}
                                  {rt.input_mapping.join(", ")}
                                </div>
                              )}
                              {rt.output_fields && rt.output_fields.length > 0 && (
                                <div style={{ color: "#4b5563", marginTop: 2 }}>
                                  <strong>Output:</strong>{" "}
                                  {rt.output_fields.join(", ")}
                                </div>
                              )}
                            </div>
                          ))}
                        </div>
                      </div>
                    )}

                    {opt.enriched_prompt && (
                      <div>
                        <div style={{ fontWeight: 600, marginBottom: 6 }}>
                          Execution Prompt:
                        </div>
                        <pre
                          style={{
                            background: "#111827",
                            color: "#f9fafb",
                            padding: 12,
                            borderRadius: 8,
                            whiteSpace: "pre-wrap",
                            fontSize: 12,
                            lineHeight: 1.5,
                          }}
                        >
                          {opt.enriched_prompt}
                        </pre>
                      </div>
                    )}
                  </div>
                )}
              </div>
            );
          })}
        </section>
      )}
    </main>
  );
}
