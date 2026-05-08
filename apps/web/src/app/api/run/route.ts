/**
 * POST /api/run
 * Body: { tool: string, args?: object }
 * Header: x-anthropic-key
 *
 * Streams Server-Sent Events:
 *   event: meta   data: { tool, startedAt }
 *   event: stderr data: { line }       (live engine logs)
 *   event: done   data: { ok, text, durationMs }
 *   event: error  data: { message }
 */
import { runHeraldTool } from "@/lib/herald";
import { ensureWorkspace, workspaceDir } from "@/lib/workspace";

export const runtime = "nodejs";
export const maxDuration = 900;

function sseLine(event: string, data: unknown): string {
  return `event: ${event}\ndata: ${JSON.stringify(data)}\n\n`;
}

export async function POST(req: Request) {
  const apiKey = req.headers.get("x-anthropic-key") ?? "";
  if (!apiKey) {
    return new Response("missing x-anthropic-key header", { status: 401 });
  }

  let body: { tool?: string; args?: Record<string, unknown> };
  try {
    body = (await req.json()) as typeof body;
  } catch {
    return new Response("invalid json body", { status: 400 });
  }

  const tool = body.tool;
  if (!tool) return new Response("tool is required", { status: 400 });

  await ensureWorkspace();
  const cwd = workspaceDir();

  const stream = new ReadableStream({
    async start(controller) {
      const enc = new TextEncoder();
      const push = (event: string, data: unknown) =>
        controller.enqueue(enc.encode(sseLine(event, data)));

      push("meta", { tool, args: body.args ?? {}, startedAt: Date.now(), cwd });

      const heartbeat = setInterval(() => {
        try {
          controller.enqueue(enc.encode(`: ping ${Date.now()}\n\n`));
        } catch {
          /* closed */
        }
      }, 15_000);

      try {
        const result = await runHeraldTool({
          tool,
          args: body.args ?? {},
          apiKey,
          cwd,
        });
        // emit a few selected stderr lines (token + timing breadcrumbs)
        const interesting = result.stderr
          .split(/\r?\n/)
          .filter((l) =>
            /(tokens|complete|streaming|pass|wrote|elapsed|error)/i.test(l)
          )
          .slice(-30);
        for (const line of interesting) push("stderr", { line });
        push("done", {
          ok: result.ok,
          text: result.text,
          durationMs: result.durationMs,
        });
      } catch (e) {
        push("error", { message: e instanceof Error ? e.message : String(e) });
      } finally {
        clearInterval(heartbeat);
        controller.close();
      }
    },
  });

  return new Response(stream, {
    headers: {
      "content-type": "text/event-stream; charset=utf-8",
      "cache-control": "no-cache, no-transform",
      connection: "keep-alive",
      "x-accel-buffering": "no",
    },
  });
}
