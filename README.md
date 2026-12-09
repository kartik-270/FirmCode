# Guardline

PR-speed security audit & self-healing platform spanning **local CLI/IDE → PR checks → production**.

See [implementation-plan.md](./implementation-plan.md) for the full architecture, roadmap, and licensing blueprint.

## Repository Layout

- `apps/web/` — Next.js dashboard (TypeScript)
- `apps/mgmt/` — Python / FastAPI SaaS management plane (`auth_service`, `admin_service`, `payment_service`, `tracking_service`)
- `apps/review_service/` — Go review orchestrator
- `apps/webhook_service/` — Go webhook ingest, verification, dedupe & supersede
- `apps/review_workers/` — Go pre-warmed container worker bootstrap & two-stage fix sandbox
- `apps/llm_service/` — Go multi-provider LLM abstraction (`.env` Bedrock / BYOK)
- `engine/` — Go core review engine, `guardline` CLI, LSP daemon & MCP server
- `providers/` — VCS provider adapters (`github`, `gitlab`)
- `extensions/` — VS Code extension, JetBrains plugin, and AI agent hooks
- `packages/schema/` — JSON schemas, OpenAPI/Protobuf contracts, and PostgreSQL migrations
- `bench/` — Benchmark corpora and replay performance harness
- `infra/` — Terraform infrastructure modules (`network`, `ecs_eks`, `aurora_rds`, `kms_s3`, `bedrock_iam`, `budget`) and `dev` (AWS Free Tier) / `prod` environments
- `docker/` & `docker-compose.yml` — Shared Go/FastAPI backend container definitions for local execution and AWS ECS deployment (`apps/web/` runs uncontainerized via Node/Vercel/Amplify)
- `docs/` — Architecture notes, API reference, and STRIDE threat model

## Local Prerequisites

- **Go** 1.24+ (for `engine/`, `providers/`, and Go backend services)
- **Python** 3.12+ (for `apps/mgmt/`)
- **Node.js** 22+ & npm (for `apps/web/` and `extensions/vscode/`)
- **Opengrep** & **Trivy** binaries on `PATH` for local T1/T2 runner execution
- **PostgreSQL 16+** & **Redis 7+** (or Docker)
