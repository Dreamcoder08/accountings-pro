# Accountings Pro — Complete Platform & 2026 AI-First Design System

Feature: Complete full-stack hexagonal accounting platform (Go API + OpenAPI + SQL schema + AI Copilot) and world-class 2026 AI-first UI/UX design system inspired by ChatGPT, Claude, and Gemini.
Status: completed

## Specs

- **S1 (OpenAPI & Schema Single Source of Truth)**: Update `contracts/openapi.yaml` and `services/api/db/migrations/001_init.sql` to define full Templates CRUD (`GET/POST /api/v1/templates`, `GET/PUT/DELETE /api/v1/templates/{id}`), Ledger validation + posted Journal Entries CRUD + Trial Balance Summary (`POST /api/v1/ledger/validate`, `GET/POST /api/v1/ledger/entries`, `DELETE /api/v1/ledger/entries/{id}`, `GET /api/v1/ledger/summary`), and AI Accounting Copilot (`POST /api/v1/copilot/assist`). Document all `400`, `404`, `409` responses.
- **S2 (Backend Hexagonal Modules & Tests)**: Complete `services/api` preserving pure Go stdlib (zero external deps) and Hexagonal Ports & Adapters:
  - `templates`: full CRUD (`GetByID`, `Update`, `Delete`, `List`, `Save`), add seeded `payroll` template so all 5 categories (`balance`, `cashflow`, `tax`, `payroll`, `audit`) have rich data.
  - `ledger`: keep `LedgerValidatorPort` (Phase 2 Rust-ready), add `EntryRepository` port + in-memory seeded adapter (4 realistic posted entries), `PostJournalEntry` (validates via `LedgerValidatorPort` first, rejects unbalanced entries with `400`), `ListJournalEntries`, `DeleteJournalEntry`, and `GetTrialBalanceSummary` (total debits, total credits, entry count, balanced ratio, per-account trial balance rows).
  - `copilot`: new hexagonal module (`domain/`, `application/ports.go` with `CopilotPort`, `adapters/ruleengine/`, `adapters/http/`) handling `POST /api/v1/copilot/assist` with deterministic Spanish/English accounting intent parsing that returns structured explanation + actionable artifacts (draft balanced journal entry, recommended templates, or trial balance analysis).
  - Update `cmd/api/main.go` CORS to allow `GET, POST, PUT, DELETE, OPTIONS` and wire all routes. Add comprehensive table-driven Go unit + HTTP handler tests (`go test -v ./...` green).
- **S3 (2026 AI-First Design System — ChatGPT / Claude / Gemini Inspired)**: Rebuild `apps/web/src/styles/app.css` and `apps/web/src/shared/ui/` with a world-class 2026 AI-first design system:
  - Semantic Tailwind v4 `@theme` tokens (obsidian/warm-zinc dark-first + crisp light mode toggle, subtle aurora/iridescent AI focus accents, hairline borders, `tabular-nums` financial typography, refined spacing/radii).
  - Zero `var()` or hex colors in `className`, strict `cn()`, React 19 (no manual `useMemo`/`useCallback`, `ref` as prop), strict TypeScript (`as const` union types, flat interfaces, zero `any`).
  - Atomic UI primitives: `Button`, `Badge`, `Card`, `Input`, `Select`, `Modal`, `EmptyState`, `Skeleton`, `Toast`, `Icons` (clean 1.5px stroke SVGs).
- **S4 (AI-First Workspace Shell, Copilot Canvas & Command Palette)**: Build the 2026 AI-first application shell in `apps/web`:
  - Collapsible left sidebar (Claude/ChatGPT-inspired) with workspace brand, live Go API health pill, primary view navigation (`Copilot`, `Ledger`, `Trial Balance`, `Templates`), recent posted entries quick-list, theme toggle, and `⌘K` shortcut trigger.
  - **AI Copilot Canvas**: centered elevated floating prompt composer with subtle aurora focus ring, suggested prompt chips, streaming-like structured response feed, and interactive **Artifacts** (e.g., draft Journal Entry artifact with 1-click "Validate" and "Post to Ledger" actions, or Template recommendation cards).
  - Global **`⌘K` Command Palette**: keyboard-driven search & navigation across views, quick actions, and templates.
- **S5 (Full Multi-Line Ledger Studio, Trial Balance & Templates CRUD UI)**:
  - **Ledger Studio**: dynamic multi-line journal entry builder (add/remove rows, account presets, debit/credit cents/decimal formatting, currency selector `USD`/`EUR`/`PEN`/`MXN`, live real-time balance indicator, Validate via `LedgerValidatorPort` + Post to Ledger) + Posted Entries ledger table with expandable lines and delete.
  - **Trial Balance & Analytics**: live KPI bento grid + Trial Balance table by account with tabular numbers and debit/credit proportion bars.
  - **Templates Library**: category filter pills, live search, Create Template modal, Edit Template modal, Delete confirmation, and "Ask Copilot" quick action.
- **S6 (Repo Hygiene, Verification & Live Servers)**: Remove stray `apps/web/~` directory, align `README.md` (`bun` commands & new endpoints), run full `make check` (`go test -v ./...`, `bun run typecheck`, `bun run build`), restart live Go API (`:8080`) and Vite dev server (`:3000`), and verify all endpoints + frontend end-to-end.

## Tasks

- [x] **T1** (S1): Lock OpenAPI 3.1 contract (`contracts/openapi.yaml`) and SQL migrations (`services/api/db/migrations/001_init.sql`). Route: inline (contract foundation before parallel writers). Commit: n/a (non-git repo).
- [x] **T2** (S2): Complete Go hexagonal backend (`templates` CRUD, `ledger` persistence + summary, `copilot` module, CORS, table-driven tests). Route: delegated writer (parallel with T3; disjoint edit surface `services/api/`). Commit: n/a.
- [x] **T3** (S3, S4, S5): Build 2026 AI-first Design System, Shell/Sidebar/Command Palette, AI Copilot Canvas, Multi-Line Ledger Studio, Trial Balance Dashboard, and Templates CRUD UI. Route: delegated writer (parallel with T2; disjoint edit surface `apps/web/`). Commit: n/a.
- [x] **T4** (S6): Seam check, repo hygiene (`apps/web/~`, `README.md`), `make check`, restart live servers, and end-to-end HTTP verification. Route: inline. Commit: n/a.

## Log

- **L1**: `termina con todo el proyecto , ademas mejora el system desing como los mejores del mundo inspirate en el diseño ui & Ux de chat gpt , claude , gemini y mas ai firts objetivo estar en la vanguardia 2026 ,`
