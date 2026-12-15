# Accountings Pro — Modular Hexagonal Architecture & 2026 AI-Native Workspace

Modern full-stack **Accountings Pro** built with **Screaming Architecture**, **Hexagonal Architecture (Ports & Adapters)**, **The Scope Rule**, and a **2026 AI-Native Design System**:

- **Backend (`services/api`)**: Go modular monolith with strict domain isolation (`domain/` has zero infrastructure imports). Vertical slices (`ledger`, `exceptions`, `briefing`, `copilot`, `templates`) own their `domain/`, `application/` (use cases + ports), and `adapters/` (`http`, `memory`, `postgres` via `pgx/v5`, `goengine`, `ruleengine`, `llm`).
- **Immutable Ledger & Periods**: Posted journal entries are immutable — corrections create linked reversing entries (`POST /api/v1/ledger/entries/{id}/reverse`), and closed accounting periods (`2026-11`) enforce `409 Conflict` locks.
- **Governed Autonomy & AI-Native 2026**:
  - **Predictive Zero-State Executive Briefing (`GET /api/v1/briefing`)**: Live close-readiness score, cash position (`1101`), open exceptions, and prioritized actions.
  - **Exception Queue (`GET /api/v1/exceptions`, `POST /api/v1/exceptions/{id}/resolve`)**: Automatic flagging of low-confidence, high-value, and duplicate-suspected entries with audit resolution notes.
  - **Hybrid LLM + RuleEngine Copilot (`POST /api/v1/copilot/assist`, `POST /api/v1/copilot/ingest`)**: OpenAI-compatible JSON LLM adapter behind `CopilotPort` with mandatory `LedgerValidatorPort` verification, deterministic fallback, and CSV/JSON/XML/text document ingestion with confidence & provenance lineage.
- **Contract (`contracts/openapi.yaml`)**: OpenAPI 3.1 single source of truth shared between the Go API and TypeScript frontend.
- **Frontend (`apps/web`)**: TypeScript + TanStack Start + TanStack Router (6 real URL routes: `/`, `/copilot`, `/ledger`, `/trial-balance`, `/exceptions`, `/templates`) + React 19 + Vite + Tailwind CSS v4 with pinned dependency versions, aligned canonical Chart of Accounts (`1101..5301`), dark/light semantic tokens, and `⌘K` Command Palette.

## API Endpoints

- `GET /health` — Service health, active storage (`postgres` | `memory`), and Copilot engine
- `GET /api/v1/briefing` — Predictive Zero-State Executive Briefing
- `GET /api/v1/ledger/accounts` — Canonical Chart of Accounts (`1101..5301`)
- `GET /api/v1/ledger/periods`, `POST /api/v1/ledger/periods/{period}/close`, `POST /api/v1/ledger/periods/{period}/reopen` — Accounting periods & close locks
- `POST /api/v1/ledger/validate` — Stateless double-entry validation (`LedgerValidatorPort`)
- `GET /api/v1/ledger/entries`, `POST /api/v1/ledger/entries`, `POST /api/v1/ledger/entries/{id}/reverse` — Immutable journal entries & reversing entries
- `GET /api/v1/ledger/summary` — Real-time Trial Balance & KPI summary
- `GET /api/v1/exceptions`, `POST /api/v1/exceptions/{id}/resolve` — Governed Autonomy Exception Queue
- `GET/POST /api/v1/templates`, `GET/PUT/DELETE /api/v1/templates/{id}` — Templates CRUD (5 categories)
- `POST /api/v1/copilot/assist`, `POST /api/v1/copilot/ingest` — Hybrid AI Copilot & multimodal document ingestion

## Quickstart

### 1. Start PostgreSQL 17 (Optional — falls back to in-memory if `DATABASE_URL` is unset)

```bash
docker compose up -d
export DATABASE_URL="postgres://accountings:accountings_dev_password@localhost:5432/accountings_pro?sslmode=disable"
```

### 2. Run the Go API

```bash
make run-api
```

Optional LLM configuration (falls back cleanly to deterministic `ruleengine` when unset):
- `OPENAI_API_KEY` or `COPILOT_LLM_API_KEY`
- `COPILOT_LLM_URL` (default: `https://api.openai.com/v1/chat/completions`)
- `COPILOT_LLM_MODEL` (default: `gpt-4o-mini`)

### 3. Run the TypeScript Frontend

```bash
cd apps/web && bun install
make dev-web
```

TanStack Start serves the app on `http://localhost:3000` and proxies `/api` and `/health` requests to `http://localhost:8080`.

### 4. Run All Checks

```bash
make check
```
