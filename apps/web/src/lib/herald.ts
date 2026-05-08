/**
 * herald.ts — spawn the herald MCP binary, do JSON-RPC over stdio,
 * make exactly one tool call, return the result.
 *
 * Each call spawns a fresh herald process. State (output/, .herald-state/)
 * lives in `cwd`. For Phase 1 single-user local dev we use one shared cwd.
 */
import { spawn } from "node:child_process";
import { join } from "node:path";
import { homedir } from "node:os";
import { readFile } from "node:fs/promises";

export type HeraldRunOpts = {
  tool: string;
  args?: Record<string, unknown>;
  apiKey: string;
  cwd: string;
  model?: string;
  baseUrl?: string;
  maxTokens?: number;
  timeoutSeconds?: number;
  binPath?: string;
  licensePath?: string;
};

export type HeraldRunResult = {
  ok: boolean;
  text: string;
  durationMs: number;
  stderr: string;
};

const DEFAULT_BIN =
  process.env.HERALD_BIN_PATH ??
  join(homedir(), ".herald", "bin", "herald.exe");
const DEFAULT_LICENSE =
  process.env.HERALD_LICENSE_PATH ?? join(homedir(), ".herald", "license");

export async function runHeraldTool(
  opts: HeraldRunOpts
): Promise<HeraldRunResult> {
  const {
    tool,
    args = {},
    apiKey,
    cwd,
    model = process.env.HELARD_DEFAULT_MODEL ?? "claude-sonnet-4-6",
    baseUrl = process.env.HELARD_BASE_URL ?? "",
    maxTokens = 32000,
    timeoutSeconds = 900,
    binPath = DEFAULT_BIN,
    licensePath = DEFAULT_LICENSE,
  } = opts;

  if (!apiKey) throw new Error("apiKey is required (BYOK)");

  let license = "";
  try {
    license = (await readFile(licensePath, "utf8")).trim();
  } catch {
    /* license file optional for OSS builds */
  }

  const env: NodeJS.ProcessEnv = {
    ...process.env,
    ANTHROPIC_API_KEY: apiKey,
    HERALD_MODEL: model,
    HERALD_MAX_TOKENS: String(maxTokens),
    HERALD_TIMEOUT_SECONDS: String(timeoutSeconds),
  };
  if (baseUrl) env.HERALD_ANTHROPIC_BASE_URL = baseUrl;
  if (license) env.HERALD_LICENSE = license;

  const t0 = Date.now();
  const child = spawn(binPath, [], { cwd, env });

  let stderr = "";
  child.stderr.on("data", (d: Buffer) => {
    stderr += d.toString();
  });

  let buf = "";
  let nextID = 0;
  const pending = new Map<number, (v: unknown) => void>();
  const MAX_BUF = 2_000_000; // 2 MB — guard against malformed/runaway stdout

  child.stdout.on("data", (d: Buffer) => {
    buf += d.toString();
    if (buf.length > MAX_BUF) {
      // protocol violation — kill child, fail any pending
      const err = new Error("herald stdout buffer overflow (>2MB without newline)");
      for (const cb of pending.values()) cb({ error: { message: err.message } });
      pending.clear();
      try { child.kill(); } catch { /* ignore */ }
      buf = "";
      return;
    }
    let idx;
    while ((idx = buf.indexOf("\n")) !== -1) {
      const line = buf.slice(0, idx).trim();
      buf = buf.slice(idx + 1);
      if (!line) continue;
      try {
        const msg = JSON.parse(line) as { id?: number };
        if (typeof msg.id === "number") {
          const cb = pending.get(msg.id);
          if (cb) {
            pending.delete(msg.id);
            cb(msg);
          }
        }
      } catch {
        /* skip non-JSON */
      }
    }
  });

  function send<T = unknown>(method: string, params?: unknown): Promise<T> {
    nextID += 1;
    const id = nextID;
    const msg = {
      jsonrpc: "2.0",
      id,
      method,
      ...(params ? { params } : {}),
    };
    return new Promise<T>((resolve, reject) => {
      pending.set(id, resolve as (v: unknown) => void);
      child.stdin.write(JSON.stringify(msg) + "\n", (err) => {
        if (err) {
          pending.delete(id);
          reject(err);
        }
      });
    });
  }

  function notify(method: string, params?: unknown) {
    const msg = { jsonrpc: "2.0", method, ...(params ? { params } : {}) };
    child.stdin.write(JSON.stringify(msg) + "\n");
  }

  const exitPromise = new Promise<number>((resolve) => {
    child.on("exit", (code) => resolve(code ?? -1));
  });

  try {
    await Promise.race([
      send("initialize", {
        protocolVersion: "2024-11-05",
        capabilities: {},
        clientInfo: { name: "helard-web", version: "0" },
      }),
      new Promise((_r, rej) =>
        setTimeout(() => rej(new Error("init timeout")), 10_000)
      ),
    ]);
    notify("notifications/initialized");

    const toolCall = (await Promise.race([
      send("tools/call", { name: tool, arguments: args }),
      new Promise((_r, rej) =>
        setTimeout(
          () => rej(new Error(`tool '${tool}' timeout (${timeoutSeconds}s)`)),
          timeoutSeconds * 1000 + 30_000
        )
      ),
    ])) as { error?: unknown; result?: { isError?: boolean; content?: Array<{ text?: string }> } };

    let ok = true;
    let text = "";
    if (toolCall.error) {
      ok = false;
      text = JSON.stringify(toolCall.error);
    } else {
      const result = toolCall.result;
      ok = !result?.isError;
      const content = result?.content ?? [];
      text = content.map((c) => c.text ?? "").join("");
    }
    return { ok, text, durationMs: Date.now() - t0, stderr };
  } finally {
    try {
      child.stdin.end();
    } catch {
      /* ignore */
    }
    await Promise.race([exitPromise, new Promise((r) => setTimeout(r, 2000))]);
    if (child.exitCode === null) child.kill();
  }
}

export async function readArtifact(
  cwd: string,
  filename: string
): Promise<string | null> {
  try {
    return await readFile(join(cwd, "output", filename), "utf8");
  } catch {
    return null;
  }
}
