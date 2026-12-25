import { NextRequest, NextResponse } from "next/server";

const ENGINE_URL =
  process.env.TASK_RECOMMENDATION_URL || "http://localhost:8080/api/recommend";

export async function POST(req: NextRequest) {
  const body = await req.json();
  const method = typeof body.method === "string" ? body.method : "none";
  const base = ENGINE_URL.replace(/\/$/, "");
  const targetUrl =
    method && method !== "none" ? `${base}/${encodeURIComponent(method)}` : base;

  try {
    const res = await fetch(targetUrl, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        instruction: body.instruction,
        tools: body.tools,
      }),
    });

    const data = await res.json();
    return NextResponse.json(data, { status: res.status });
  } catch (err) {
    return NextResponse.json(
      {
        error: `Failed to reach task-recommendation engine at ${ENGINE_URL}: ${
          err instanceof Error ? err.message : "unknown error"
        }`,
      },
      { status: 502 }
    );
  }
}
