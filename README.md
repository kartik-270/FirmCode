# FirmCode

Automated code security audit and self-healing platform spanning **local developer workflows, AI coding agents, GitHub Pull Requests, and a web dashboard**.

FirmCode catches secrets, SAST vulnerabilities, vulnerable or hallucinated dependencies, IaC misconfigurations, and AI-introduced code smells at commit speed—then generates and sandbox-verifies minimal fixes developers can accept in one click.

---

## Key Capabilities

- **Diff-First Pull Request Speed:** Scans changed files plus a bounded dependency cone rather than blocking PRs on full-repository scans, and immediately cancels superseded runs on rapid pushes.
- **Four-Tier Progressive Analysis:**
  - **T0 — Instant (`< 2s`):** Embedded in-memory secret scanning (Gitleaks), custom Go AST banned patterns, config linting, and online-assisted hallucinated/typosquatted package checks.
  - **T1 — Fast (`< 30s`):** Diff-scoped Opengrep SAST (`--taint-intrafile` cross-function within a file), OSV-Scanner CVE lookups, SPDX license checks, and Trivy IaC config scanning.
  - **T2 — Deep (`1–5m`, async):** Pure-Go Tree-sitter call-graph and cone slicing, full-cone Opengrep passes, CVE reachability, and Trivy container image review.
  - **T3 — AI Reasoning (async on survivors):** Secret- and PII-scrubbed LLM triage and exploitability verification (`.env`-configured Bedrock model profiles or BYOK); strictly advisory unless deterministically verified.
- **Verified Self-Healing:** Deterministic codemods, semver dependency bumps, and LLM patches run through a **two-stage verification sandbox** (controlled dependency hydration followed by zero-egress build/test execution) before surfacing as GitHub diff suggestions or fallback fix PRs.
- **Git-Managed Policy & Zero Standing Code Retention:** Policy configuration lives exclusively in Git (always evaluated from a PR's base branch so PRs cannot weaken their own gates). Customer source code is fetched into wiped ephemeral `tmpfs` and destroyed after each scan.

---

## Architecture Overview

FirmCode uses a decoupled **8-service polyglot backend**, a shared **Go core engine**, and a **non-containerized Next.js frontend**:

```text
Clients & VCS                   Management Plane (FastAPI)        Review Plane (Go)
─────────────────────────       ──────────────────────────        ─────────────────────────
• Go CLI / Git Hooks / LSP      • auth_service    (:8001)         • webhook_service (:8081)
• VS Code / JetBrains / MCP     • admin_service   (:8002)         • review_service  (:8082)
• AI Agent Stop Hooks           • payment_service (:8003)         • llm_service     (:8083)
• Next.js 16 Web (:3000)        • tracking_service(:8004)         • review_workers  (shards)
• GitHub App Webhooks                    │                                 │
                                         └──────────► PostgreSQL 16 ◄──────┘
                                                      (mgmt.* / core.* + RLS)
                                                      + Redis 7 (Streams / Pub/Sub)
                                                      + AWS S3 / KMS
```

### Component Breakdown

- **Frontend (`apps/web/`):** Next.js `16.5.1` (React `19.3`, TypeScript, Tailwind CSS `4.3`) kept **outside Docker containers** for fast local Node development and direct deployment on Vercel, AWS Amplify, or Node.
- **Management Plane (`apps/mgmt/` — Python / FastAPI):**
  - `auth_service` (`:8001`) — GitHub OAuth, sessions, RBAC, and CLI device-code authentication.
  - `admin_service` (`:8002`) — VCS installations, repository settings, audit logs, and read-only policy dry-run previews.
  - `payment_service` (`:8003`) — Stripe subscription lifecycle and usage gating.
  - `tracking_service` (`:8004`) — Posture/MTTR analytics and local telemetry ingestion (metadata only, no source code).
- **Core Review Plane (`apps/` — Go 1.24):**
  - `webhook_service` (`:8081`) — HMAC signature verification, delivery deduplication, and Redis Pub/Sub supersede cancellation.
  - `review_service` (`:8082`) — Diff planning, baseline diffing, findings lifecycle, and GitHub Check Run / annotation publishing.
  - `review_workers` — Fast-recycled containers running Gitleaks, OSV-Scanner, Opengrep, Trivy, Tree-sitter slicing, and two-stage fix verification sandboxes.
  - `llm_service` (`:8083`) — Provider-agnostic LLM abstraction (Amazon Bedrock via `.env` tier variables or BYOK) with in-memory secret and PII scrubbing.
- **Core Engine & Developer Tooling (`engine/`):** Pure-Go (`CGO_ENABLED=0`) planner, runners, Tree-sitter slicer, cache, codemod fixer, CLI binary, Language Server Protocol (LSP) daemon, and Model Context Protocol (MCP) server.

---

## Repository Layout

- `apps/web/` — Next.js dashboard (TypeScript, non-containerized)
- `apps/mgmt/` — FastAPI SaaS management plane (`auth_service`, `admin_service`, `payment_service`, `tracking_service`) + shared factory
- `apps/webhook_service/` — Go webhook ingest, verification, deduplication, and supersede cancellation
- `apps/review_service/` — Go scan orchestrator, baseline diffing, and findings API
- `apps/review_workers/` — Go worker runner and two-stage fix-verification sandbox
- `apps/llm_service/` — Go multi-provider LLM router and secret/PII redactor
- `engine/` — Go core review library, CLI entrypoint, LSP daemon, MCP server, and rule packs (`custom/`, `oss/`)
- `providers/` — VCS provider abstraction and adapters (`github/`, `gitlab/`)
- `extensions/` — VS Code extension, JetBrains plugin, and AI coding-agent hook configs
- `packages/schema/` — JSON schemas (`finding.schema.json`, `policy.schema.json`), OpenAPI/Protobuf contracts, and PostgreSQL migrations (`mgmt.*` and `core.*`)
- `docker/` & `docker-compose.yml` — Shared multi-stage Go/FastAPI Dockerfiles and local backend stack
- `infra/` — Terraform modules (`network`, `ecs_eks`, `aurora_rds`, `kms_s3`, `bedrock_iam`, `budget`) with `dev` (AWS Free Tier) and `prod` environments
- `bench/` — Benchmark corpora and PR replay latency/precision harness
- `docs/` — Architecture notes, API overview, and STRIDE threat model stub

---

## Containerization & AWS Infrastructure

- **Containers:** All 8 backend services, PostgreSQL 16, and Redis 7 are wired in `docker-compose.yml` via two shared Dockerfiles (`docker/go-service.Dockerfile` and `apps/mgmt/Dockerfile`). `apps/web/` runs uncontainerized.
- **AWS Free-Tier / Minimal-Cost Dev (`infra/envs/dev`):**
  - Uses **Amazon ECS**  on a Free-Tier eligible `t3.micro` EC2 instance with AWS SSM access.
  - Uses Single-AZ **RDS PostgreSQL** (`db.t3.micro`, 20 GB locked storage) instead of Aurora Serverless v2 .
  - SSE-S3 `AES256` instead of KMS CMKs , expires S3 artifacts after 30 days, and sets an AWS Budgets monthly spend alert.
- **Production (`infra/envs/prod`):** Scales to ECS Fargate, Aurora PostgreSQL Serverless v2, NAT Gateway, rotating KMS CMKs, and extended artifact retention.

---

## Local Prerequisites & Quickstart

### Prerequisites
- **Go** `1.24+` (`engine/`, `providers/`, Go services)
- **Python** `3.12+` (`apps/mgmt/`)
- **Node.js** `22+` & `npm` (`apps/web/`, `extensions/vscode/`)
- **Docker & Docker Compose** (backend containers, PostgreSQL 16, Redis 7)
- **Opengrep** & **Trivy** binaries on `PATH` for local T1/T2 scanner runs
- **Terraform** `1.9+` (for `infra/` provisioning)

### Running Locally
1. **Configure environment:**
   ```bash
   cp .env.example .env
   ```
2. **Start containerized backend services, PostgreSQL, and Redis:**
   ```bash
   docker compose up --build
   ```
3. **Start the non-containerized Next.js dashboard:**
   ```bash
   cd apps/web
   npm install
   npm run dev
   ```
4. **Validate Terraform:**
   ```bash
   cd infra/envs/dev
   terraform init
   terraform validate
   ```
