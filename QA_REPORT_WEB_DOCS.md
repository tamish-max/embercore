# QA Report — Web, Docs & CI/CD

**Date:** 2025-07-17
**Scope:** `apps/web/`, docs, `.github/`, `examples/`, root configs
**Excludes:** Go engine code (`packages/engine/`)

---

## 1. 🔴 Critical — Broken builds, wrong info, security issues

### C1. Next.js 16 production build fails — upstream bug

- **File:** `apps/web/` (all pages affected)
- **Issue:** `next build` fails with `InvariantError: Expected workStore to be initialized` during `/_global-error` prerendering. This is a confirmed Next.js 16.2.5 upstream bug ([vercel/next.js#84994](https://github.com/vercel/next.js/issues/84994)). `next dev` works perfectly. TypeScript check passes cleanly.
- **Status:** Upstream bug — no user-side workaround available. Monitor the Next.js issue for a fix. `pnpm dev` is the supported workflow.
- **Mitigation:** Added `global-error.tsx` with minimal inline-styled fallback (no external deps) so it's ready when the bug is fixed.

### C2. ROADMAP.md — Phase statuses completely outdated

- **File:** `ROADMAP.md`
- **Issue:** Phase 1 shown as "🧭 Next up" and Phase 2 as "💭 Exploring". Per actual project status: Phase 0 ✅, Phase 1 ✅ Complete, Phase 2 🧭 In progress (Apollo, Hephaestus, web dashboard shipped).
- **Fix:** Update all phase statuses and sub-items.

### C3. CHANGELOG.md — [Unreleased] section empty

- **File:** `CHANGELOG.md`
- **Issue:** Says "_Nothing yet._" despite all of Phase 1 and partial Phase 2 being shipped.
- **Fix:** Populate with all features shipped since v0.1.0.

### C4. README.md — Roadmap table outdated

- **File:** `README.md` (lines 279–284)
- **Issue:** Shows Phase 1 as "🧭 Next up" and Phase 2 as "💭 Exploring".
- **Fix:** Update to match corrected ROADMAP.md.

### C5. Web app package named `helard-sketch`

- **File:** `apps/web/package.json`
- **Issue:** Package name is `helard-sketch` — old internal name, not `embercore-web`.
- **Fix:** Rename to `@embercore/web`.

### C6. Pervasive `helard`/`herald` branding in web app

- **Files:** `herald.ts`, `workspace.ts`, `error.tsx`, `app/plan/page.tsx`, `setup/page.tsx`
- **Issue:** Internal references to `helard` and `herald` (old project name) throughout the web app — user-visible strings, env vars, localStorage keys. End users will see "helard" in the UI.
- **Fix:** Update user-facing strings to "Embercore". Keep env var names and localStorage keys stable with comments explaining legacy naming.

### ~~C7. `docs/quickstart.md` links to non-existent files~~

- **Status:** Resolved — `mcp.md` and `contributing.md` both exist in `docs/`.

### C8. `docs/agents.md` shows wrong agent statuses

- **File:** `docs/agents.md`
- **Issue:** Apollo and Hephaestus shown as "💭 Phase 2" (exploring), but they have shipped.
- **Fix:** Update to reflect shipped status.

### C9. `mock-data.ts` — Apollo and Hephaestus marked `coming-soon`

- **File:** `apps/web/src/lib/mock-data.ts`
- **Issue:** Agent status for Apollo and Hephaestus is `coming-soon` but both are shipped.
- **Fix:** Change to `active`.

---

## 2. 🟡 Important — Accessibility, broken links, outdated docs

### I1. `CODE_OF_CONDUCT.md` — Formatting completely broken

- **File:** `CODE_OF_CONDUCT.md`
- **Issue:** Entire document is on a single line. Headings, lists, and paragraphs are not rendered. Uses `_` instead of `*` for some list items inconsistently.
- **Fix:** Reformat with proper line breaks and consistent markdown.

### I2. `docs/agents.md` — Broken anchor link

- **File:** `docs/agents.md` (line 3)
- **Issue:** Links to `../README.md#agents--the-greek-pantheon` but actual README heading is `## 🏛 The Agents` (anchor: `#-the-agents`).
- **Fix:** Update anchor.

### I3. `docs/quickstart.md` — Documents CLI commands that don't exist

- **File:** `docs/quickstart.md`
- **Issue:** References `embercore plan`, `embercore run`, `embercore resume`, `embercore status` CLI commands. These are future planned features. Confusing for users who try them.
- **Fix:** Add note that CLI commands are coming in a future release, and emphasize the web app and MCP workflows that work today.

### I4. Missing `rel="noopener noreferrer"` on external links

- **File:** `apps/web/src/app/setup/page.tsx` (line 33)
- **Issue:** Link to `console.anthropic.com` opens in new tab without `rel="noopener noreferrer"`.
- **Fix:** Add the attribute.

### I5. `error.tsx` references old `[helard]` branding in console

- **File:** `apps/web/src/app/error.tsx` (line 13)
- **Issue:** `console.error('[helard]', error)` — should be `[embercore]`.
- **Fix:** Update string.

### I6. Unused `StatusBadge` component in plan detail page

- **File:** `apps/web/src/app/plans/[id]/page.tsx` (lines 269–282)
- **Issue:** `StatusBadge` function is defined but never used (duplicate of the one in `plans/page.tsx`).
- **Fix:** Remove unused component.

### I7. Default Next.js assets in `public/`

- **Files:** `public/vercel.svg`, `public/next.svg`, `public/globe.svg`, `public/file.svg`, `public/window.svg`
- **Issue:** Default Next.js scaffold SVGs that are not used and don't belong in an Embercore project.
- **Fix:** Remove unused default assets.

### I8. `pnpm-workspace.yaml` includes `examples/*` but no packages there

- **File:** `pnpm-workspace.yaml`
- **Issue:** Includes `examples/*` as workspace packages, but example directories don't have `package.json` files. pnpm will silently ignore them but it's misleading.
- **Fix:** Remove `examples/*` from workspace config.

### ~~I9. `docs/architecture.md` — Still says "Coming soon"~~

- **Status:** Resolved — docs have been fully updated with comprehensive content.

### ~~I10. `docs/agents.md` — Still says "Coming soon"~~

- **Status:** Resolved — docs have been fully updated with comprehensive content.

---

## 3. 🟢 Nice to Have — Polish, consistency, minor improvements

### N1. Hermes emoji inconsistency

- `README.md` agent table uses ⚡ for Hermes, but `mock-data.ts` uses 🏃.

### N2. `app/app/plan/` route is oddly nested

- The plan workflow lives at `/app/plan` which creates a `src/app/app/plan/` directory. Consider moving to `/plan` or `/workflow`.

### N3. Sidebar shows `v0.1` — consider showing full version

- `apps/web/src/components/sidebar.tsx` hardcodes `v0.1`.

### N4. `app/plan/page.tsx` header shows "helard" branding circle

- Line 355–358: The header area shows a black circle and "helard" text. Should be Embercore branding.

### N5. CI workflow has only one Go version in matrix

- `.github/workflows/ci.yml`: Go matrix only includes `1.25.x`. Consider adding `1.23.x` since docs say Go 1.23+ is required.

### N6. Dependabot npm config at `/` — could also cover `apps/web`

- Dependabot only monitors root `/` for npm. Since `apps/web` has its own `package.json`, consider adding a separate entry or verifying the root config catches nested packages.

### N7. Copyright year in LICENSE says 2026

- `CHANGELOG.md` mentions "Copyright © 2026 Tamish Mhatre" — likely should be 2025.
