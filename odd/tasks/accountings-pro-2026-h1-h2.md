# Accountings Pro — Horizonte 1 (Foundations) & Horizonte 2 (AI-Native 2026)

Feature: Upgrade Accountings Pro from advanced demo to production-grade Hexagonal / Screaming Architecture accounting platform with immutable ledger reversals, accounting periods, Postgres persistence, real TanStack Router routes, pinned dependencies, hybrid LLM+ruleengine Copilot with document ingestion, Governed Autonomy Exception Queue, and Predictive Zero-State Executive Briefing.
Status: completed

## Specs

- **S1 (Git Baseline, OpenAPI 3.1 Contract & SQL Migrations)**:
  - Initialize Git repository on `main`, fix `.gitignore` (`apps/web/src/routeTree.gen.ts`), and branch `feat/h1-h2-ai-native-2026`.
  - Update `contracts/openapi.yaml` and `services/api/db/migrations/001_init.sql` (+ `002_h1_h2_immutability_periods_exceptions.sql`) as single source of truth:
    - Replace mutable `DELETE /api/v1/ledger/entries/{id}` with immutable `POST /api/v1/ledger/entries/{id}/reverse` (returns `201` with reversing `PostedEntry`, `404` if missing, `409` if already reversed or period closed).
    - Add Accounting Periods endpoints: `GET /api/v1/ledger/periods`, `POST /api/v1/ledger/periods/{period}/close`, `POST /api/v1/ledger/periods/{period}/reopen`. Posting or reversing in a closed period returns `409 Conflict`.
    - Add Chart of Accounts endpoint: `GET /api/v1/ledger/accounts` returning canonical codes (`1101..5301`).
    - Add `period`, `status` (`posted|reversed`), `reversalOfEntryId`, `reversedByEntryId`, and `provenance` (`sourceType`, `sourceRef`, `confidence`, `reasoning`) to `PostedEntry` and `journal_entries`.
    - Add Governed Autonomy Exception Queue endpoints: `GET /api/v1/exceptions` (`?status=open|resolved`), `POST /api/v1/exceptions/{id}/resolve` (`action: "approve"|"dismiss"`, `note`).
    - Add Predictive Zero-State Briefing endpoint: `GET /api/v1/briefing`.
    - Extend Copilot: `POST /api/v1/copilot/assist` (adds `confidence`, `provenance`, optional `attachment`) and `POST /api/v1/copilot/ingest` (parses CSV/JSON/XML/text invoices & receipts into balanced draft entries with provenance and confidence).
- **S2 (Go Backend — Immutability, Periods, Exceptions, Briefing & Postgres Adapter)**:
  - Preserve strict Hexagonal Ports & Adapters + Screaming Architecture (`internal/ledger`, `internal/templates`, `internal/copilot`, `internal/exceptions`, `internal/briefing`).
  - `ledger`: immutable entries (`GetByID`, `Save`, `MarkReversed`, `List`, no `Delete`), `ReverseJournalEntry` (swaps debits/credits, validates, links `reversalOfEntryId`/`reversedByEntryId`), `PeriodRepository` (`ListPeriods`, `GetPeriod`, `UpsertPeriod` seeded with `2026-11` closed and `2026-12` open), `ListAccounts`.
  - `exceptions`: new vertical slice (`domain`, `application`, `adapters/memory`, `adapters/postgres`, `adapters/http`) that evaluates posted entries against governed autonomy policies (low confidence `< 0.85`, high value `>= $25,000`, duplicate reference/amount) and manages open/approved/dismissed exception resolution.
  - `briefing`: new vertical slice (`domain`, `application`, `adapters/http`) synthesizing live period close readiness, open exceptions, posted volume, cash balance (`1101`), anomalies, and prioritized actions.
  - `postgres`: real `pgx/v5` adapter implementing `TemplateRepository`, `EntryRepository`, `PeriodRepository`, and `ExceptionRepository` when `DATABASE_URL` is configured (with automatic idempotent schema/seed bootstrap), falling back cleanly to in-memory adapters when `DATABASE_URL` is unset.
- **S3 (Go Backend — Hybrid LLM + RuleEngine Copilot & Document Ingestion)**:
  - Add `services/api/internal/copilot/adapters/llm` (`HybridEngine`) behind `CopilotPort`: calls OpenAI-compatible JSON endpoint via stdlib `net/http` when `COPILOT_LLM_API_KEY` / `OPENAI_API_KEY` is set, ALWAYS validates any drafted entry through `LedgerValidatorPort`, and falls back deterministically to `ruleengine` when unconfigured or on error/invalid draft.
  - Implement `POST /api/v1/copilot/ingest` supporting CSV bank rows, JSON invoices, XML/UBL snippets, and plain-text receipts -> balanced draft journal entry with `confidence` and `provenance` (`sourceType: "document"`, `sourceRef: fileName`).
  - Table-driven Go tests (`go test -v -count=1 ./...`) covering all new domain rules, HTTP status codes (`200/201/400/404/409`), hybrid fallback, ingestion, and reversals.
- **S4 (Frontend Foundations — Pinned Deps, Real TanStack Router Routes & Account Code Alignment)**:
  - Pin exact versions in `apps/web/package.json` (zero `"latest"`).
  - Align `ACCOUNT_PRESETS` in `apps/web/src/shared/lib/format.ts` with backend `1101..5301` so Copilot/Ledger account labels never fall back to `"Custom Account"`.
  - Create real URL routes in `apps/web/src/routes/`: `/` (Briefing), `/copilot`, `/ledger`, `/trial-balance`, `/exceptions`, `/templates` using shared workspace layout in `__root.tsx` / layout component; update `Sidebar.tsx` and `CommandPaletteModal.tsx` to use TanStack Router navigation.
- **S5 (Frontend — Immutability Reversals, Accounting Periods & Governance UX)**:
  - Replace delete button in `JournalEntriesList.tsx` with **Reverse Entry** action + confirmation modal, showing `Reversed` / `Reversal of ...` lineage badges and inline `Provenance` / `Confidence` pills.
  - Add **Accounting Periods** control bar in Ledger Studio (`2026-12 Open` / `2026-11 Closed` with Close/Reopen actions and clear `409` feedback when attempting to post in a closed period).
- **S6 (Frontend — AI-Native 2026: Executive Briefing, Exception Queue & Document Dropzone)**:
  - **Executive Briefing (`/`)**: Predictive Zero-State dashboard with close readiness score, open exceptions banner, cash & volume KPIs, detected anomalies, and 1-click jump actions.
  - **Exception Queue (`/exceptions`)**: Governed Autonomy review surface with filter tabs (`Open`, `Resolved`), confidence badges, anomaly reason explanations, and Approve / Dismiss actions with audit note.
  - **Copilot Document Ingestion (`/copilot`)**: Drag-and-drop / file-picker attachment bar for `.csv`, `.json`, `.txt`, `.xml` invoices/receipts/statements calling `POST /api/v1/copilot/ingest`, rendering interactive `DraftEntryArtifact` with confidence gradient and provenance trace.
- **S7 (Verification, Live Postgres & E2E Proof)**:
  - Verify `make check` (`go test -count=1 ./...`, `bun run typecheck`, `bun run build`).
  - Start Docker Postgres (`docker-compose.yml`), boot Go API against real Postgres, verify data persists across API restart.
  - Verify live frontend routes in browser (`gentle-browser` / HTTP checks), update `README.md`, and run independent `gentle-ai-verify` for High Risk items (item 1: schema/immutability, item 3: replacing `DELETE /entries/{id}`).

- **S8 (Award-Winning shadcn/ui Design System, OKLCH Editorial Palette & Offline Account Alignment)**:
  - Align all 12 offline `ACCOUNT_PRESETS` labels in `apps/web/src/shared/lib/format.ts` verbatim with `services/api/internal/ledger/domain/entry.go` (`4101` Consulting Revenue, `4102` SaaS Subscription Revenue, etc.).
  - Adopt `shadcn/ui` architecture: install pinned `class-variance-authority`, add `apps/web/components.json`, expose full shadcn/ui Tailwind v4 OKLCH semantic tokens (`--background`, `--foreground`, `--card`, `--primary`, `--secondary`, `--muted`, `--accent`, `--destructive`, `--border`, `--input`, `--ring`, `--radius`) while preserving compatibility with existing utility classes.
  - Replace the generic emerald/indigo/purple AI template palette with an editorial award-winning fintech palette (**Atelier Obsidian & Warm Alabaster**: warm carbon surfaces + burnished champagne/brass primary + muted verdigris/crimson/ochre financial semantics in dark mode; Swiss warm alabaster + obsidian/bronze in light mode) with WCAG AA contrast and `Instrument Serif` + `Plus Jakarta Sans` + `JetBrains Mono` (`tabular-nums`) typography.
  - Upgrade `apps/web/src/shared/ui/` primitives (`Button`, `Badge`, `Card`, `Input`, `Select`, `Modal`, `EmptyState`, `Skeleton`, `Toast`) with `cva`, `data-slot`, specular 1px hairlines, and refined micro-elevation; polish all 6 workspace views.
  - Verify visually in `gentle-browser` (screenshot inspection in dark & light mode), pass `make check`, and merge `feat/h1-h2-ai-native-2026` into `main`.

## Tasks

- [x] **T1** (S1): Initialize Git baseline + feature branch, update OpenAPI 3.1 contract, SQL migrations (`001_init.sql` + `002_h1_h2.sql`), and `docker-compose.yml` port check. Route: inline. Commit: `1af12d5`.
- [x] **T2** (S2, S3): Implement Go backend Horizonte 1 & 2 (`ledger` immutability/reversals/periods/accounts, `exceptions` slice, `briefing` slice, `postgres` `pgx/v5` adapters, `copilot` hybrid LLM + document ingestion, full table-driven tests). Route: delegated writer (`gentle-ai-worker`, parallel with T3; disjoint surface `services/api/`). Commit: `be1d477`.
- [x] **T3** (S4, S5, S6): Implement Frontend Horizonte 1 & 2 (pinned `package.json`, aligned accounts, real TanStack Router routes, Reversals & Periods UI, Executive Briefing `/`, Exception Queue `/exceptions`, Copilot Document Dropzone `/copilot`). Route: delegated writer (`gentle-ai-worker`, parallel with T2; disjoint surface `apps/web/`). Commit: `34d588f`.
- [x] **T4** (S7): Seam check, `make check`, live Postgres persistence verification, live browser verification across all routes, `README.md` update, and independent `gentle-ai-verify`. Route: inline + verifier. Commit: `0e17867`.
- [x] **T5** (S8): Fix offline account label alignment (`4101`/`4102`), upgrade Design System to `shadcn/ui` (`cva` + OKLCH Atelier Obsidian / Swiss Paper palette + editorial typography), inspect live screenshots, verify `make check`, and merge `feat/h1-h2-ai-native-2026` into `main`. Route: delegated writer (`gentle-ai-worker`, context backstop). Commit: `3d734d9`.

## Log

- **L1**: `bien autorizo todo and continue` / `yes autorizo todo and continue parece que tienes problemas con engram y mas cuestiona con informacion actual de gentleman programing y sus repos and corrije`
