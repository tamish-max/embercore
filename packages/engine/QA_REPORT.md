# Embercore Engine — QA Review Report

**Date:** 2025-07-17
**Reviewer:** Copilot QA (automated)
**Scope:** All Go source files in `packages/engine/`

---

## 1. Critical — Must Fix Before Release

### C-1: Path traversal in state management

**File:** `internal/state/state.go:47-52, 63-81`
Filenames/paths are joined directly without sanitization. Attackers can escape the intended directory using `..` segments or absolute paths.
**Fix:** Clean/validate paths with `filepath.Clean`, reject absolute paths and `..` segments.

### C-2: Race condition in file-based locking

**File:** `internal/state/state.go:133-155`
Lock acquisition uses non-atomic read-then-write. Two callers can acquire the same lock simultaneously.
**Fix:** Use `O_CREATE|O_EXCL` for atomic lock creation; store PID + start-time for ownership verification.

### C-3: Nil pointer dereference in `ValidatePlan`

**File:** `agents/athena/plan.go:67-95`
`ValidatePlan` does not guard against `plan == nil`, causing a panic.
**Fix:** Add `if plan == nil { return fmt.Errorf("plan spec is nil") }` at the top.

### C-4: Nil pointer dereference — Athena provider

**File:** `agents/athena/athena.go:35-94`
`GeneratePlan` calls `a.provider.Complete` without nil-checking `a.provider`. Panics if provider is unset.
**Fix:** Validate provider in constructor or at method entry.

### C-5: Nil pointer dereference — Hermes hestia dependency

**File:** `agents/hermes/hermes.go:64-83`
`ExecutePlan` uses `h.hestia` unconditionally. Nil `hestia` causes panic.
**Fix:** Validate `hestia` at construction time or before use.

### C-6: Nil pointer dereference — Hephaestus dependencies

**File:** `agents/hephaestus/hephaestus.go:60-162`
`h.provider` and `h.hestia` used without nil guards in multiple code paths.
**Fix:** Validate dependencies at construction time.

### C-7: XSS / HTML injection in assembler output

**File:** `agents/hephaestus/assembler.go:26-47, 112-125`
Raw `headline`, `body`, `ctaText`, URLs, and brand fields are written directly into HTML without escaping.
**Fix:** Use `html.EscapeString()` or `html/template` for all user-supplied values.

---

## 2. Important — Should Fix Soon

### I-1: Context not propagated in tool handlers

**Files:** `tools/run_research.go`, `run_brand.go`, `run_ux.go`, `assemble_plan.go`, `pm_plan.go`, `run_workflow.go`
All tool handlers ignore the incoming `context.Context` and use `context.Background()`. Cancellations and timeouts from MCP callers are silently dropped.
**Fix:** Thread `ctx` through to all LLM and state calls.

### I-2: Race condition — shared claude client in `run_gtm.go`

**File:** `tools/run_gtm.go:70-88`
A single `claude.New()` client is shared across two goroutines with no synchronization.
**Fix:** Create one client per goroutine, or ensure the client is concurrency-safe.

### I-3: HTTP status codes not checked in DuckDuckGo search

**File:** `internal/search/ddg.go:47-55, 78-81`
Non-200 responses are parsed as HTML, hiding upstream failures.
**Fix:** Check `resp.StatusCode` and return an error on non-2xx.

### I-4: Transaction rollback errors ignored in migrations

**File:** `internal/store/migrations.go:98-118`
Rollback is not deferred and rollback errors are silently dropped.
**Fix:** `defer tx.Rollback()` after `Begin()` and handle commit errors.

### I-5: Duplicate plan types across packages

**Files:** `agents/athena/plan.go` (`PlanSpec/InputSpec/StepSpec`) vs `plan/plan.go` (`Spec/Input/Step`)
Duplicate type definitions create drift risk and maintenance burden.
**Fix:** Unify on the shared `plan` package or create explicit adapters.

### I-6: Dead/contradictory persistence logic in Athena

**File:** `agents/athena/athena.go:78-82`
`shouldPersist := opts.Persist` then `if !shouldPersist && opts.Persist { ... }` can never be true.
**Fix:** Correct the conditional logic.

### I-7: `ExtractYAML` only handles fenced YAML

**File:** `agents/athena/extract.go:10-33`
If the LLM returns valid YAML without code fences, extraction silently fails.
**Fix:** Fall back to raw YAML parsing when no fences are found.

### I-8: Blog frontmatter tag injection

**File:** `agents/hephaestus/assembler.go:156-158`
`tags` field is inserted raw into YAML frontmatter, enabling injection.
**Fix:** Quote/encode tags safely.

### I-9: `json.MarshalIndent` error ignored

**File:** `agents/hephaestus/assembler.go:252-253`
**Fix:** Handle the error and return it.

### I-10: Persistence errors silently downgraded

**File:** `agents/hephaestus/hephaestus.go:151-159`
Persistence failures are logged as warnings, potentially hiding data loss.
**Fix:** Make error handling configurable or surface errors.

### I-11: Run status update errors ignored

**File:** `agents/hermes/hermes.go:94-109`
**Fix:** Return or log these errors.

### I-12: Resume logic has dead code — prior outputs never reused

**File:** `agents/hermes/hermes.go:121-149`
`priorOutputs` is built but never used; resumed steps lose context.
**Fix:** Seed prior outputs from completed checkpoints.

### I-13: Non-atomic plan/run persistence in Hestia

**File:** `agents/hestia/hestia.go:41-56, 60-84`
Plan status is updated before run creation; if `CreateRun` fails, plan stays in an inconsistent state.
**Fix:** Wrap operations in a transaction.

### I-14: Checkpoint ordering assumption in ResumeRun

**File:** `agents/hestia/hestia.go:118-139`
Assumes checkpoints arrive in order without sorting.
**Fix:** Sort by sequence/time or query for the latest directly.

### I-15: `os.Setenv` errors ignored in CLI commands

**Files:** `cmd/embercore/plan.go:31-37`, `resume.go:30-35`, `run.go:34-39`
**Fix:** Check and handle `os.Setenv` errors.

### I-16: `json.Marshal` error ignored in request_approval

**File:** `tools/request_approval.go:108-109`
**Fix:** Handle marshal failure and return a tool error.

### I-17: Write errors silently ignored in state persistence

**File:** `internal/state/state.go:193-205, 220-237`
Session metadata can silently fail to persist.
**Fix:** Return/log errors and propagate to callers.

### I-18: Stale lock detection is platform-dependent

**File:** `internal/state/state.go:140-151`
`os.FindProcess` + `Signal(nil)` is fragile and Windows-incompatible.
**Fix:** Use atomic lock semantics or store PID + start time.

### I-19: ctxguard can exceed limits

**File:** `internal/ctxguard/guard.go:18-21, 52-56`
Truncation marker is appended after slicing, so output can exceed `maxChars`.
**Fix:** Account for marker size in the budget.

### I-20: Logger `Raw` ignores write errors

**File:** `internal/logger/logger.go:11-25`
**Fix:** Return or handle write errors from `WriteString`.

### I-21: Approval loop doesn't validate decision payload

**File:** `tools/run_workflow.go:141-182`
Iterative stage loop continues even with malformed/empty approval notes.
**Fix:** Validate `result.Notes` before continuing iteration.

### I-22: Hermes persists only plan name, not actual YAML

**File:** `agents/hermes/hermes.go:72-77`
Only `spec.Name` is saved as `yamlContent`; the actual plan is lost.
**Fix:** Serialize the real YAML content for persistence.

---

## 3. Nice to Have — Improvements

### N-1: Missing godoc comments on exported types

**Files:** `main.go:21`, `cmd/embercore/main.go:12`, `internal/logger/logger.go`
Exported identifiers (`Version`, `L`) lack documentation.

### N-2: Dead code — `extractKeywordsFromResult`

**File:** `agents/apollo/apollo.go:174-180`
Always returns `nil`. Remove or implement.

### N-3: Unused type — `Responsive`

**File:** `agents/hephaestus/types.go:50-52`
Defined but never used. Remove or implement.

### N-4: `maxSteps` computed but unused in Athena prompt

**File:** `agents/athena/prompt.go:7-73`
Computed but never inserted into the prompt.

### N-5: UTF-8 truncation risk

**Files:** `tools/run_workflow.go:154-155`, `tools/run_gtm.go:79`
String slicing by byte index can split multi-byte runes.
**Fix:** Use `[]rune` or `utf8` package for safe truncation.

### N-6: Agent construction patterns inconsistent

Apollo/Hephaestus use option constructors, Athena/Hermes accept direct deps, Hestia embeds store.
**Fix:** Standardize dependency injection across all agents.

### N-7: No DB ping after open

**File:** `internal/store/store.go:21-44`
`New` doesn't call `db.PingContext`, so broken connections pass silently.

### N-8: Retry backoff leaks timers

**File:** `internal/claude/client.go:300-327`
`time.After` can leak under heavy cancellation.
**Fix:** Use `time.NewTimer` with `defer Stop()`.

### N-9: DDGMulti silently drops query failures

**File:** `internal/search/ddg.go:84-106`
Makes debugging search issues hard.

### N-10: `os.MkdirAll` error ignored in `defaultDBPath()`

**File:** `cmd/embercore/main.go:38-44`

### N-11: Regex-based HTML/CSS inliner is fragile

**File:** `agents/hephaestus/assembler.go:289-313`
Can mis-handle attributes/escaping. Consider using an HTML parser.

### N-12: Tests rely on relative file paths

**File:** `agents/athena/athena_test.go:145-154`
Can break across different working directories.

### N-13: Thin error-path test coverage across agents

**Files:** `apollo_test.go`, `athena_test.go`, `hermes_test.go`, `hestia_test.go`, `hephaestus_test.go`
Missing tests for: nil inputs, provider timeouts, context cancellation, malformed LLM output, persistence failures, resume with zero checkpoints.

### N-14: e2e test effectively skipped

**File:** `e2e/e2e_test.go:111-118`
`TestMain_FailsFastWithoutAPIKey` provides no real coverage.

### N-15: Error wrapping uses `%s` instead of `%w`

**Files:** `agents/athena/athena.go:68-71`, `internal/state/state.go:181-183`, `tools/run_workflow.go:225-241`
Prevents `errors.Is`/`errors.As` from working upstream.

### N-16: Template data not validated before execution

**File:** `agents/hephaestus/hephaestus.go:85-94`
Required template fields are not checked before `Execute`.

### N-17: Possible `fatalf` dead code

**File:** `cmd/embercore/main.go:72-74`
Appears unreferenced.

### N-18: Provider nil-receiver guard missing

**Files:** `internal/provider/anthropic.go:44-109`, `internal/provider/openai.go:50-114`
Methods on nil `*Provider` will panic.

### N-19: Search fallback degrades silently

**File:** `internal/claude/client.go:157-179`
Falls back to training knowledge after search failure without surfacing the reason.

### N-20: Status command swallows DB errors

**File:** `cmd/embercore/status.go:79-98`
Errors from `GetLatestRun` / `ListCheckpointsByPlan` are silently ignored.

---

## 4. Summary Statistics

| Metric                       | Count |
| ---------------------------- | ----- |
| **Go source files reviewed** | 68    |
| **Critical issues**          | 7     |
| **Important issues**         | 22    |
| **Nice-to-have issues**      | 20    |
| **Total issues**             | 49    |

### Issues by Category

| Category                                  | Critical | Important | Nice-to-have |
| ----------------------------------------- | -------- | --------- | ------------ |
| Nil pointer dereference                   | 4        | 0         | 2            |
| Security (XSS, path traversal, injection) | 2        | 2         | 0            |
| Race conditions / concurrency             | 1        | 1         | 0            |
| Missing error handling                    | 0        | 9         | 4            |
| Architecture / code duplication           | 0        | 2         | 2            |
| Context propagation                       | 0        | 1         | 0            |
| Dead code / unused types                  | 0        | 2         | 4            |
| Test coverage gaps                        | 0        | 0         | 4            |
| Go best practices                         | 0        | 1         | 4            |
| Data integrity / persistence              | 0        | 4         | 0            |

### Files with Most Issues

| File                             | Issues |
| -------------------------------- | ------ |
| `agents/hephaestus/assembler.go` | 5      |
| `internal/state/state.go`        | 5      |
| `agents/hermes/hermes.go`        | 4      |
| `agents/athena/athena.go`        | 3      |
| `agents/hestia/hestia.go`        | 3      |
| `tools/run_workflow.go`          | 3      |

### Recommendations

1. **Immediate priority:** Fix all Critical items (C-1 through C-7) — these are nil panics, security vulnerabilities, and race conditions that can cause crashes or data exposure in production.
2. **Next sprint:** Address Important items, prioritizing context propagation (I-1), race conditions (I-2), and data integrity (I-13, I-14).
3. **Ongoing:** Standardize agent construction patterns (N-6), unify plan types (I-5), and expand test coverage for error paths (N-13).
