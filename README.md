# Accountings Pro — Modular Hexagonal Architecture & 2026 AI-First Workspace

Modern full-stack **Accountings Pro** built with **Screaming Architecture**, **Hexagonal Architecture (Ports & Adapters)**, and a **2026 AI-first Design System** inspired by ChatGPT, Claude, and Gemini:

- **Backend (`services/api`)**: Pure Go stdlib (zero external dependencies) modular monolith. Business modules (`templates`, `ledger`, `copilot`) own their `domain/`, `application/` (use cases + ports), and `adapters/` (HTTP, in-memory persistence, rule/validation engines).
- **Contract (`contracts/openapi.yaml`)**: OpenAPI 3.1 single source of truth shared between the Go API and the TypeScript frontend.
- **Frontend (`apps/web`)**: TypeScript + TanStack Start + React 19 + Vite + Tailwind CSS v4 structured with Screaming Architecture (`src/modules/{copilot,ledger,templates,workspace}`), Container/Presentational separation, Atomic UI primitives (`src/shared/ui/`), dark/light theme tokens, and a global `⌘K` Command Palette.
- **Phase 2 Rust / LLM Adapter Strategy**: Double-entry validation is hidden behind `ledger/application.LedgerValidatorPort` and AI assistance behind `copilot/application.CopilotPort`, enabling drop-in Rust or external LLM adapters without touching domain or HTTP layers.

## Project Structure

```text
accountings-pro/
├── contracts/
│   └── openapi.yaml
├── docker-compose.yml
├── Makefile
├── services/
│   └── api/
│       ├── cmd/api/main.go
│       ├── db/
│       │   ├── migrations/001_init.sql
│       │   └── queries/templates.sql
│       ├── sqlc.yaml
│       └── internal/
│           ├── platform/httpx/
│           ├── templates/
│           │   ├── domain/
│           │   ├── application/
│           │   └── adapters/{memory,http}/
│           ├── ledger/
│           │   ├── domain/
│           │   ├── application/
│           │   └── adapters/{goengine,memory,http}/
│           └── copilot/
│               ├── domain/
│               ├── application/
│               └── adapters/{ruleengine,http}/
└── apps/
    └── web/
        └── src/
            ├── styles/app.css
            ├── shared/{lib,ui}/
            └── modules/{copilot,ledger,templates,workspace}/
```

## API Endpoints

- `GET /health` — Service health check
- `GET /api/v1/templates`, `POST /api/v1/templates`, `GET/PUT/DELETE /api/v1/templates/{id}` — Full Templates CRUD (5 categories: `balance`, `cashflow`, `tax`, `payroll`, `audit`)
- `POST /api/v1/ledger/validate` — Stateless double-entry validation (`LedgerValidatorPort`)
- `GET /api/v1/ledger/entries`, `POST /api/v1/ledger/entries`, `DELETE /api/v1/ledger/entries/{id}` — Posted Journal Entries book
- `GET /api/v1/ledger/summary` — Real-time Trial Balance & KPI summary
- `POST /api/v1/copilot/assist` — Bilingual (EN/ES) AI Accounting Copilot with interactive draft artifacts & template recommendations

## Quickstart

### 1. Run the Go API

```bash
make run-api
```

The API listens on `http://localhost:8080` by default (override with `PORT`).

### 2. Run the TypeScript Frontend

```bash
cd apps/web && bun install
make dev-web
```

TanStack Start serves the app on `http://localhost:3000` and proxies `/api` and `/health` requests to `http://localhost:8080`.

### 3. Run All Checks

```bash
make check
```

### 4. Optional Local PostgreSQL

```bash
docker compose up -d
```
