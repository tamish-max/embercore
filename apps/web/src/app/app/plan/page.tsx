'use client';

/**
 * The 5-stage helard pipeline driven from the browser. Stages run one at a
 * time, with H-checkpoints rendered between Research/Brand/UX/GTM. State is
 * kept in localStorage so a reload picks back up.
 */
import { useEffect, useMemo, useRef, useState } from 'react';

type Stage = {
  id: 'pm_plan' | 'run_research' | 'run_brand' | 'run_ux' | 'run_gtm' | 'assemble_plan';
  label: string;
  artifact?: string;
  checkpoint?: 'H1' | 'H2' | 'H3' | 'H4';
};

const STAGES: Stage[] = [
  { id: 'pm_plan', label: 'PM Brief', artifact: 'pm_brief_for_agent1.md' },
  { id: 'run_research', label: 'Research', artifact: '01_research.md', checkpoint: 'H1' },
  {
    id: 'run_brand',
    label: 'Brand & Messaging',
    artifact: '02_brand_messaging.md',
    checkpoint: 'H2',
  },
  { id: 'run_ux', label: 'UX & Onboarding', artifact: '03_ux.md', checkpoint: 'H3' },
  { id: 'run_gtm', label: 'Go-to-market', artifact: '04_go_to_market.md', checkpoint: 'H4' },
  { id: 'assemble_plan', label: 'Final Plan', artifact: 'final_product_plan.md' },
];

type StageState = 'pending' | 'running' | 'needs_checkpoint' | 'done' | 'error';

type StageMem = {
  state: StageState;
  output?: string;
  durationMs?: number;
  error?: string;
  startedAt?: number;
};

type RunMemory = {
  brief: string;
  stages: Record<string, StageMem>;
  notes: Record<string, string>;
};

const STORAGE_KEY = 'helard.run.v1';
const BRIEF_MIN = 20;
const BRIEF_MAX = 10_000;

function loadMemory(): RunMemory {
  if (typeof window === 'undefined') return { brief: '', stages: {}, notes: {} };
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) return JSON.parse(raw) as RunMemory;
  } catch {
    /* corrupt — start fresh */
  }
  return { brief: '', stages: {}, notes: {} };
}

function saveMemory(m: RunMemory) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(m));
  } catch {
    /* quota — ignore for now */
  }
}

function getApiKey(): string {
  if (typeof window === 'undefined') return '';
  return localStorage.getItem('helard.anthropic_key') ?? '';
}

function classifyError(raw: string): string {
  const s = raw.toLowerCase();
  if (s.includes('401') || s.includes('invalid_api_key') || s.includes('authentication')) {
    return 'Anthropic rejected the API key — check or rotate it on /setup.';
  }
  if (s.includes('429') || s.includes('rate_limit')) {
    return 'Rate limited by Anthropic. Wait a minute and retry.';
  }
  if (s.includes('aborterror') || s.includes('aborted')) {
    return 'Cancelled.';
  }
  if (s.includes('overloaded') || s.includes('503')) {
    return 'Anthropic overloaded. Retry in a moment.';
  }
  return raw;
}

/* ── status icons (inline SVG) ── */
function StatusIcon({ state }: { state: StageState }) {
  if (state === 'running') {
    return (
      <svg className="status-icon status-icon-running" viewBox="0 0 16 16" aria-hidden="true">
        <circle cx="8" cy="8" r="6" strokeDasharray="28 28" strokeLinecap="round" />
      </svg>
    );
  }
  if (state === 'done') {
    return (
      <svg className="status-icon status-icon-done" viewBox="0 0 16 16" aria-hidden="true">
        <circle cx="8" cy="8" r="7" />
        <path
          d="M4.5 8.2 L7 10.5 L11.5 6"
          stroke="#F6F4EF"
          fill="none"
          strokeWidth="1.6"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    );
  }
  if (state === 'error') {
    return (
      <svg className="status-icon status-icon-error" viewBox="0 0 16 16" aria-hidden="true">
        <circle cx="8" cy="8" r="6.5" />
        <path d="M5.5 5.5 L10.5 10.5 M10.5 5.5 L5.5 10.5" strokeLinecap="round" />
      </svg>
    );
  }
  if (state === 'needs_checkpoint') {
    return (
      <svg className="status-icon status-icon-checkpoint" viewBox="0 0 16 16" aria-hidden="true">
        <rect x="3" y="3" width="10" height="10" transform="rotate(45 8 8)" />
      </svg>
    );
  }
  // pending
  return (
    <svg className="status-icon status-icon-pending" viewBox="0 0 16 16" aria-hidden="true">
      <circle cx="8" cy="8" r="6" />
    </svg>
  );
}

const STATE_LABEL: Record<StageState, string> = {
  pending: 'queued',
  running: 'running',
  needs_checkpoint: 'checkpoint',
  done: 'done',
  error: 'error',
};

export default function PlanPage() {
  const [mem, setMem] = useState<RunMemory>(() => loadMemory());
  const [tail, setTail] = useState<string[]>([]);
  const [checkpointDraft, setCheckpointDraft] = useState<string>('');
  const [briefError, setBriefError] = useState<string>('');
  const apiKey = useMemo(() => getApiKey(), []);
  const abortRef = useRef<AbortController | null>(null);
  const recoveryShown = useRef(false);

  useEffect(() => saveMemory(mem), [mem]);

  // on mount: detect zombie "running" states (reload mid-run)
  useEffect(() => {
    if (recoveryShown.current) return;
    recoveryShown.current = true;
    let recovered = false;
    setMem((m) => {
      const stages = { ...m.stages };
      for (const k of Object.keys(stages)) {
        if (stages[k].state === 'running') {
          stages[k] = {
            ...stages[k],
            state: 'error',
            error: 'Run interrupted (page reloaded). Click retry to resume.',
          };
          recovered = true;
        }
      }
      return recovered ? { ...m, stages } : m;
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function setStage(id: string, patch: Partial<StageMem>) {
    setMem((m) => ({
      ...m,
      stages: { ...m.stages, [id]: { ...(m.stages[id] ?? { state: 'pending' }), ...patch } },
    }));
  }

  function cancel() {
    abortRef.current?.abort();
  }

  async function runStage(idx: number) {
    const stage = STAGES[idx];
    if (!apiKey) {
      alert('Paste your Anthropic key on /setup first.');
      return;
    }
    setTail([]);
    setStage(stage.id, {
      state: 'running',
      error: undefined,
      output: undefined,
      durationMs: undefined,
      startedAt: Date.now(),
    });

    const args: Record<string, unknown> = {};
    if (stage.id === 'pm_plan') args.brief_path = './product_brief.md';
    if (stage.id === 'run_brand' && mem.notes.H1) args.extra_notes = mem.notes.H1;
    if (stage.id === 'run_ux' && mem.notes.H2) args.extra_notes = mem.notes.H2;
    if (stage.id === 'run_gtm' && mem.notes.H3) args.extra_notes = mem.notes.H3;
    if (stage.id === 'assemble_plan' && mem.notes.H4) args.extra_notes = mem.notes.H4;

    const ctl = new AbortController();
    abortRef.current = ctl;

    try {
      const res = await fetch('/api/run', {
        method: 'POST',
        headers: { 'content-type': 'application/json', 'x-anthropic-key': apiKey },
        body: JSON.stringify({ tool: stage.id, args }),
        signal: ctl.signal,
      });
      if (!res.ok || !res.body) {
        setStage(stage.id, {
          state: 'error',
          error: classifyError(`HTTP ${res.status} ${await res.text().catch(() => '')}`),
        });
        return;
      }
      const reader = res.body.getReader();
      const dec = new TextDecoder();
      let buf = '';
      let event: string | null = null;
      let dataLine: string | null = null;

      const dispatch = () => {
        // Spec: dispatch on blank line. Reset event after dispatch.
        if (dataLine == null) {
          event = null;
          return;
        }
        try {
          const data = JSON.parse(dataLine);
          if (event === 'stderr') {
            setTail((t) => [...t.slice(-30), data.line as string]);
          } else if (event === 'done') {
            const next: StageState =
              data.ok && stage.checkpoint ? 'needs_checkpoint' : data.ok ? 'done' : 'error';
            setStage(stage.id, {
              state: next,
              output: data.text as string,
              durationMs: data.durationMs as number,
              error: data.ok ? undefined : classifyError(String(data.text ?? 'tool error')),
            });
          } else if (event === 'error') {
            setStage(stage.id, {
              state: 'error',
              error: classifyError(String(data.message ?? 'unknown error')),
            });
          }
        } catch {
          /* ignore malformed payload */
        }
        event = null;
        dataLine = null;
      };

      while (true) {
        const { value, done } = await reader.read();
        if (done) break;
        buf += dec.decode(value, { stream: true });
        let nlIdx;
        while ((nlIdx = buf.indexOf('\n')) !== -1) {
          const line = buf.slice(0, nlIdx).replace(/\r$/, '');
          buf = buf.slice(nlIdx + 1);
          if (line === '') {
            dispatch();
            continue;
          }
          if (line.startsWith(':')) continue;
          if (line.startsWith('event: ')) event = line.slice(7).trim();
          else if (line.startsWith('data: ')) {
            dataLine = (dataLine ?? '') + line.slice(6);
          }
        }
      }
      // flush trailing event if stream ended without final blank
      dispatch();
    } catch (e) {
      const isAbort =
        (e as { name?: string })?.name === 'AbortError' ||
        String(e).toLowerCase().includes('abort');
      setStage(stage.id, {
        state: 'error',
        error: isAbort ? 'Cancelled.' : classifyError(String(e)),
      });
    } finally {
      if (abortRef.current === ctl) abortRef.current = null;
    }
  }

  async function approveCheckpoint(idx: number, cp: 'H1' | 'H2' | 'H3' | 'H4') {
    const notes = checkpointDraft.trim();
    const body = `# Checkpoint ${cp}\n\n## Decision\n\n**APPROVE**\n\n## Notes carried forward\n\n${
      notes || '(no additional notes)'
    }\n`;
    await fetch('/api/checkpoint', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ checkpoint: cp, body }),
    });
    setMem((m) => ({ ...m, notes: { ...m.notes, [cp]: notes } }));
    setStage(STAGES[idx].id, { state: 'done' });
    setCheckpointDraft('');
  }

  async function startBrief() {
    const trimmed = mem.brief.trim();
    if (trimmed.length < BRIEF_MIN) {
      setBriefError(`Brief is too short — write at least ${BRIEF_MIN} characters.`);
      return;
    }
    if (trimmed.length > BRIEF_MAX) {
      setBriefError(`Brief is too long — max ${BRIEF_MAX} characters.`);
      return;
    }
    if (!apiKey) {
      setBriefError('No Anthropic key set. Visit /setup first.');
      return;
    }
    setBriefError('');
    await fetch('/api/brief', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ brief: trimmed }),
    });
    runStage(0);
  }

  function reset() {
    if (!confirm('Clear everything and start fresh?')) return;
    abortRef.current?.abort();
    localStorage.removeItem(STORAGE_KEY);
    setMem({ brief: '', stages: {}, notes: {} });
    setTail([]);
  }

  const allDone = STAGES.every((s) => mem.stages[s.id]?.state === 'done');
  const anyStarted = Object.keys(mem.stages).length > 0;

  return (
    <main className="mx-auto max-w-3xl px-5 sm:px-6 py-10">
      <header className="mb-10 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="h-6 w-6 rounded-full bg-ink" />
          <span className="text-[15px] tracking-tight font-medium">embercore</span>
          <span className="meta ml-2">plan</span>
        </div>
        <div className="flex items-center gap-3">
          <a className="meta hover:text-ink transition-colors" href="/setup">
            BYOK
          </a>
          <button
            className="btn-dotted"
            onClick={reset}
            aria-label="Reset run"
            disabled={!anyStarted && !mem.brief}
          >
            Reset
          </button>
        </div>
      </header>

      {!anyStarted && (
        <section className="card mb-10" aria-labelledby="brief-h">
          <p className="meta mb-3">Step 01 · Brief</p>
          <h2 id="brief-h" className="text-[26px] tracking-tight mb-4 font-medium">
            Tell Embercore what you built.
          </h2>
          <textarea
            value={mem.brief}
            onChange={(e) => {
              setMem((m) => ({ ...m, brief: e.target.value }));
              if (briefError) setBriefError('');
            }}
            placeholder={`A 5–10 line markdown brief.

What it is. Who it's for. What launched. What success looks like.`}
            aria-label="Product brief"
            className="field min-h-[200px] leading-relaxed"
          />
          <div className="mt-2 flex items-center justify-between">
            <span className="meta">{mem.brief.trim().length} chars</span>
            {briefError && <span className="pill-status is-error">{briefError}</span>}
          </div>
          <div className="mt-4 flex flex-wrap gap-3 items-center">
            <button className="btn-solid" onClick={startBrief}>
              Run plan →
            </button>
            <span className="meta">{apiKey ? 'key set' : 'no key — set on /setup first'}</span>
          </div>
        </section>
      )}

      <ol className="space-y-2" aria-label="Pipeline stages">
        {STAGES.map((s, i) => {
          const m = mem.stages[s.id];
          const state: StageState = m?.state ?? 'pending';
          const previousDone = i === 0 || mem.stages[STAGES[i - 1].id]?.state === 'done';
          const stateClass =
            state === 'running'
              ? 'is-running'
              : state === 'needs_checkpoint'
                ? 'is-checkpoint'
                : state === 'done'
                  ? 'is-done'
                  : state === 'error'
                    ? 'is-error'
                    : 'is-pending';

          return (
            <li key={s.id}>
              <article
                className={`card ${stateClass}`}
                role="region"
                aria-label={`Stage ${i + 1}: ${s.label} — ${STATE_LABEL[state]}`}
              >
                <div className="flex items-center gap-3 mb-1">
                  {state === 'running' && <span className="running-pulse" aria-hidden="true" />}
                  <StatusIcon state={state} />
                  <span className="meta meta-strong">
                    {String(i + 1).padStart(2, '0')} · {s.label}
                  </span>
                  <span
                    className={`pill-status is-${state === 'needs_checkpoint' ? 'checkpoint' : state} ml-auto`}
                  >
                    {STATE_LABEL[state]}
                    {m?.durationMs ? ` · ${Math.round(m.durationMs / 1000)}s` : ''}
                  </span>
                </div>

                {state === 'pending' && previousDone && anyStarted && (
                  <div className="mt-3">
                    <button className="btn-solid" onClick={() => runStage(i)}>
                      Run stage {i + 1}
                    </button>
                  </div>
                )}

                {state === 'running' && (
                  <div className="mt-3">
                    <div className="flex items-center justify-between mb-2">
                      <p className="text-[13px] text-ink-soft">
                        Engine running — typically 30s–2min on Sonnet.
                      </p>
                      <button
                        className="btn-dotted"
                        onClick={cancel}
                        aria-label="Cancel running stage"
                      >
                        Cancel
                      </button>
                    </div>
                    <div
                      className="log-tail"
                      role="log"
                      aria-live="polite"
                      aria-label="Engine log tail"
                    >
                      {tail.length === 0 ? (
                        <div className="log-empty">waiting for output…</div>
                      ) : (
                        tail.map((line, k) => (
                          <div key={k} className="log-line">
                            <span>{line}</span>
                          </div>
                        ))
                      )}
                    </div>
                  </div>
                )}

                {state === 'needs_checkpoint' && s.checkpoint && (
                  <div className="mt-4">
                    <p className="meta meta-accent mb-3">
                      CHECKPOINT {s.checkpoint} · review &amp; approve
                    </p>
                    <p className="text-[13.5px] text-ink-soft mb-3 leading-relaxed">
                      Read the artifact below. Add notes that should steer the next agent
                      (optional). Then approve.
                    </p>
                    <details className="mb-3">
                      <summary className="meta cursor-pointer hover:text-ink transition-colors">
                        ▸ View artifact ({s.artifact})
                      </summary>
                      <pre className="prose mt-3">{m?.output}</pre>
                    </details>
                    <textarea
                      value={checkpointDraft}
                      onChange={(e) => setCheckpointDraft(e.target.value)}
                      placeholder="Optional: notes for the next agent."
                      aria-label={`Notes for checkpoint ${s.checkpoint}`}
                      className="field min-h-[80px]"
                    />
                    <div className="mt-3 flex flex-wrap gap-3">
                      <button
                        className="btn-solid"
                        onClick={() => {
                          approveCheckpoint(i, s.checkpoint!).then(() => runStage(i + 1));
                        }}
                      >
                        Approve {s.checkpoint} & continue →
                      </button>
                    </div>
                  </div>
                )}

                {state === 'done' && s.artifact && m?.output && (
                  <details className="mt-3">
                    <summary className="meta cursor-pointer hover:text-ink transition-colors">
                      ▸ View {s.artifact}
                    </summary>
                    <pre className="prose mt-3">{m.output}</pre>
                  </details>
                )}

                {state === 'error' && (
                  <div className="mt-3">
                    <p className="text-[13px] mb-3" style={{ color: 'var(--st-error)' }}>
                      {m?.error ?? 'Unknown error'}
                    </p>
                    <button className="btn-dotted" onClick={() => runStage(i)}>
                      Retry stage {i + 1}
                    </button>
                  </div>
                )}
              </article>

              {i < STAGES.length - 1 && (
                <div
                  className={`stage-connector ${
                    state === 'done' ? 'is-done' : state === 'pending' ? 'is-pending' : ''
                  }`}
                  aria-hidden="true"
                />
              )}
            </li>
          );
        })}
      </ol>

      {allDone && (
        <section className="card-dark mt-10">
          <p className="meta mb-3" style={{ color: '#A8A6A0' }}>
            DRAFTS
          </p>
          <h2 className="text-[26px] tracking-tight mb-3 font-medium">
            Plan approved. Drafts unlocked.
          </h2>
          <p className="mb-2 text-[14.5px]" style={{ color: '#D9D6CF' }}>
            (Coming in S2 — for now you have the assembled plan in
            <code className="font-mono ml-1">final_product_plan.md</code>.)
          </p>
        </section>
      )}
    </main>
  );
}
