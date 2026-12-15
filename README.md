<div align="center">

# Accountings Pro

**AI-Native, Immutable Double-Entry Accounting Platform built with Hexagonal Architecture, PostgreSQL 17, and an Editorial `shadcn/ui` Design System.**

[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)](services/api/go.mod)
[![React 19](https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=black)](apps/web/package.json)
[![TanStack Start](https://img.shields.io/badge/TanStack_Start-1.170-FF4154?style=flat-square)](apps/web/package.json)
[![Tailwind CSS v4](https://img.shields.io/badge/Tailwind_CSS-v4_OKLCH-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white)](apps/web/src/styles/app.css)
[![shadcn/ui](https://img.shields.io/badge/shadcn%2Fui-cva-18181B?style=flat-square)](apps/web/components.json)
[![PostgreSQL 17](https://img.shields.io/badge/PostgreSQL-17_pgx%2Fv5-4169E1?style=flat-square&logo=postgresql&logoColor=white)](docker-compose.yml)
[![OpenAPI 3.1](https://img.shields.io/badge/OpenAPI-3.1-6BA539?style=flat-square&logo=openapiinitiative&logoColor=white)](contracts/openapi.yaml)

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hero-briefing-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/hero-briefing-light.png" />
  <img alt="Accountings Pro — Predictive Zero-State Executive Briefing" src="docs/assets/hero-briefing-dark.png" width="760" />
</picture>

*Adapts automatically to your system theme: **Atelier Obsidian** (dark) & **Swiss Paper & Ink** (light).*

</div>

---

## Live Walkthrough (Video & Animated Preview)

<div align="center">

![Accountings Pro — Full Product Walkthrough](docs/assets/demo.gif)

**[Watch full-resolution walkthrough video (`docs/assets/demo.mp4`)](docs/assets/demo.mp4)**

</div>

---

## Why Accountings Pro

Most accounting demos are mutable CRUD tables with a chatbot bolted on. **Accountings Pro** is engineered around real financial invariants and 2026 AI-native UX patterns:

| Capability | What it delivers |
| :--- | :--- |
| **Immutable Double-Entry Ledger** | Posted entries are never deleted. Corrections create linked reversing entries (`POST /reverse`) with full audit lineage, and closed accounting periods enforce `409 Conflict` locks. |
| **Governed Autonomy & Exception Queue** | Automatically flags low-confidence (`< 85%`), high-value (`>= $25,000`), and suspected duplicate postings so finance teams review exceptions instead of every routine entry. |
| **Hybrid AI Copilot + Document Ingestion** | OpenAI-compatible LLM behind `CopilotPort` with mandatory `LedgerValidatorPort` verification, deterministic fallback, and `.csv` / `.json` / `.xml` / `.txt` invoice ingestion with inline confidence & provenance. |
| **Predictive Zero-State Executive Briefing** | Opens directly on live close readiness, cash position (`1101`), open exceptions, and prioritized close actions instead of an empty dashboard. |
| **Strict Hexagonal & Screaming Architecture** | Vertical business slices (`ledger`, `exceptions`, `briefing`, `copilot`, `templates`) with **zero infrastructure imports** in `domain/` and hot-swappable `pgx/v5` PostgreSQL or in-memory adapters. |
| **Editorial `shadcn/ui` OKLCH Design System** | Built with `cva`, `data-slot`, Tailwind CSS v4 semantic OKLCH tokens, `Instrument Serif` + `Plus Jakarta Sans` + `JetBrains Mono` (`tabular-nums`), and `⌘K` Command Palette. |

---

## Visual Tour

<table>
  <tr>
    <td width="50%" align="center">
      <strong>AI Copilot · Document Ingestion & Provenance</strong><br />
      <img src="docs/assets/copilot-ingestion.png" alt="AI Copilot Document Ingestion" />
    </td>
    <td width="50%" align="center">
      <strong>Double-Entry Ledger · Periods & Reversals</strong><br />
      <img src="docs/assets/ledger-studio.png" alt="Double-Entry Ledger Studio" />
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <strong>Governed Autonomy · Exception Queue</strong><br />
      <img src="docs/assets/exceptions-queue.png" alt="Exception Queue" />
    </td>
    <td width="50%" align="center">
      <strong>Trial Balance & Analytics</strong><br />
      <img src="docs/assets/trial-balance.png" alt="Trial Balance & Analytics" />
    </td>
  </tr>
</table>

---

## Architecture at a Glance

**Interactive diagram:** [Hexagonal & Screaming Architecture — source-backed explorer](docs/architecture.html) (standalone HTML, works offline; source: [`docs/architecture.archify.json`](docs/architecture.archify.json)).

```mermaid
flowchart LR
  subgraph Web["apps/web · TanStack Start + React 19 + shadcn/ui"]
    R1["/ Briefing"]
    R2["/copilot · Ingestion"]
    R3["/ledger · Reversals"]
    R4["/exceptions · Governance"]
    R5["/trial-balance · /templates"]
  end

  subgraph API["services/api · Go Hexagonal Monolith"]
    HTTP["HTTP Adapters\n(OpenAPI 3.1 Contract)"]
    APP["Application Services & Ports\n(Ledger · Exceptions · Briefing · Copilot · Templates)"]
    DOM["Pure Domain\n(Zero pgx / net/http imports)"]
    PG["Postgres Adapter (pgx/v5)\n+ Memory Fallback"]
    LLM["Hybrid Copilot Adapter\n(LLM + Deterministic Validator)"]
  end

  DB[("PostgreSQL 17\nImmutable Ledger & Audit")]

  Web -->|"/api/v1/*"| HTTP
  HTTP --> APP
  APP --> DOM
  APP --> PG --> DB
  APP --> LLM
```

---

## Quickstart (60 Seconds)

### 1. Start PostgreSQL 17 *(optional — falls back to in-memory if `DATABASE_URL` is unset)*

```bash
docker compose up -d
export DATABASE_URL="postgres://accountings:accountings_dev_password@localhost:5432/accountings_pro?sslmode=disable"
```

### 2. Start the Go API (`:8080`)

```bash
make run-api
```

### 3. Start the Frontend (`:3000`)

```bash
cd apps/web && bun install
make dev-web
```

Open **`http://localhost:3000`** — Vite proxies `/api` and `/health` automatically to `http://localhost:8080`.

### 4. Run Full Verification Suite

```bash
make check
```

Runs `go test -v ./...`, `bun run typecheck` (`tsc --noEmit`), and `bun run build` (client + SSR).

Regenerate the 16:9 README screenshots and walkthrough (`demo.mp4` / `demo.gif`) with `make media` while the dev server is running. Requires `ffmpeg` and the Playwright Chromium binary (`cd apps/web && bunx playwright install chromium` once).

---

<details>
<summary><strong>API Endpoints Reference (OpenAPI 3.1)</strong></summary>

| Method & Path | Purpose |
| :--- | :--- |
| `GET /health` | Service health, active storage (`postgres` \| `memory`), and Copilot engine |
| `GET /api/v1/briefing` | Predictive Zero-State Executive Briefing & close readiness |
| `GET /api/v1/ledger/accounts` | Canonical Chart of Accounts (`1101..5301`) |
| `GET /api/v1/ledger/periods` | List accounting periods (`open` \| `closed`) |
| `POST /api/v1/ledger/periods/{period}/close` | Lock accounting period (`409` on subsequent posts/reversals) |
| `POST /api/v1/ledger/periods/{period}/reopen` | Reopen closed accounting period |
| `POST /api/v1/ledger/validate` | Stateless double-entry validation (`LedgerValidatorPort`) |
| `GET/POST /api/v1/ledger/entries` | List or post immutable journal entries with provenance |
| `POST /api/v1/ledger/entries/{id}/reverse` | Create linked reversing entry (`201`, `404`, `409`) |
| `GET /api/v1/ledger/summary` | Live Trial Balance & aggregate metrics |
| `GET /api/v1/exceptions` | Filterable Exception Queue (`open`, `approved`, `dismissed`, `resolved`, `all`) |
| `POST /api/v1/exceptions/{id}/resolve` | Approve or dismiss an exception with audit note |
| `GET/POST /api/v1/templates`, `GET/PUT/DELETE /api/v1/templates/{id}` | Accounting Templates CRUD (5 categories) |
| `POST /api/v1/copilot/assist` | Hybrid AI Copilot (LLM when configured + deterministic validator/fallback) |
| `POST /api/v1/copilot/ingest` | Ingest `.csv`, `.json`, `.xml`, or `.txt` into a validated draft entry |

Full contract: [`contracts/openapi.yaml`](contracts/openapi.yaml).

</details>

<details>
<summary><strong>Optional LLM Environment Variables</strong></summary>

| Variable | Default | Description |
| :--- | :--- | :--- |
| `DATABASE_URL` | *(empty → memory)* | PostgreSQL connection string (`pgx/v5`) |
| `OPENAI_API_KEY` / `COPILOT_LLM_API_KEY` | *(empty → ruleengine)* | Enables live LLM drafting behind `CopilotPort` |
| `COPILOT_LLM_URL` | `https://api.openai.com/v1/chat/completions` | OpenAI-compatible chat completions endpoint |
| `COPILOT_LLM_MODEL` | `gpt-4o-mini` | Model identifier for structured JSON output |

</details>
