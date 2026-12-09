-- Initial PostgreSQL schema for Guardline (mgmt.* and core.*).
-- Row-Level Security (RLS) policies on tenant_id are added as services wire DB access.

CREATE SCHEMA IF NOT EXISTS mgmt;
CREATE SCHEMA IF NOT EXISTS core;

CREATE TABLE IF NOT EXISTS mgmt.tenants (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    plan TEXT NOT NULL DEFAULT 'free',
    kms_key_ref TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mgmt.users (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    email TEXT NOT NULL,
    role TEXT NOT NULL,
    sso_subject TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mgmt.provider_installations (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    external_installation_id TEXT NOT NULL,
    permissions_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS mgmt.subscriptions (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    stripe_customer_id TEXT,
    stripe_subscription_id TEXT,
    plan TEXT NOT NULL,
    status TEXT NOT NULL,
    current_period_end TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS mgmt.usage_counters (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    period_start DATE NOT NULL,
    scans_count INTEGER NOT NULL DEFAULT 0,
    llm_tokens_used BIGINT NOT NULL DEFAULT 0,
    fix_prs_count INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS mgmt.cli_device_codes (
    id UUID PRIMARY KEY,
    device_code_hash TEXT NOT NULL,
    user_code TEXT NOT NULL,
    user_id UUID REFERENCES mgmt.users(id) ON DELETE CASCADE,
    tenant_id UUID REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS mgmt.api_keys (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES mgmt.users(id) ON DELETE CASCADE,
    hash TEXT NOT NULL,
    scopes TEXT[] NOT NULL DEFAULT '{}',
    expires_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS mgmt.notification_configs (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES mgmt.tenants(id) ON DELETE CASCADE,
    repo_id UUID,
    channel TEXT NOT NULL,
    target_ref TEXT NOT NULL,
    events TEXT[] NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS mgmt.audit_log (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target TEXT NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    ts TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS core.repositories (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    installation_id UUID NOT NULL,
    external_id TEXT NOT NULL,
    full_name TEXT NOT NULL,
    default_branch TEXT NOT NULL,
    policy_hash TEXT,
    last_baseline_sha TEXT
);

CREATE TABLE IF NOT EXISTS core.pull_requests (
    id UUID PRIMARY KEY,
    repo_id UUID NOT NULL REFERENCES core.repositories(id) ON DELETE CASCADE,
    pr_number INTEGER NOT NULL,
    latest_head_sha TEXT NOT NULL,
    active_scan_id UUID,
    check_run_id BIGINT,
    summary_comment_id BIGINT,
    status TEXT NOT NULL,
    UNIQUE (repo_id, pr_number)
);

CREATE TABLE IF NOT EXISTS core.webhook_deliveries (
    delivery_id TEXT NOT NULL,
    provider TEXT NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (provider, delivery_id)
);

CREATE TABLE IF NOT EXISTS core.scans (
    id UUID PRIMARY KEY,
    repo_id UUID NOT NULL REFERENCES core.repositories(id) ON DELETE CASCADE,
    trigger TEXT NOT NULL,
    pr_number INTEGER,
    base_sha TEXT NOT NULL,
    head_sha TEXT NOT NULL,
    status TEXT NOT NULL,
    tier_reached TEXT,
    plan_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    duration_ms_by_tier JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE TABLE IF NOT EXISTS core.scan_jobs (
    id UUID PRIMARY KEY,
    scan_id UUID NOT NULL REFERENCES core.scans(id) ON DELETE CASCADE,
    tier TEXT NOT NULL,
    shard INTEGER NOT NULL,
    worker_id TEXT,
    status TEXT NOT NULL,
    cache_hit_ratio DOUBLE PRECISION,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS core.findings (
    id UUID PRIMARY KEY,
    repo_id UUID NOT NULL REFERENCES core.repositories(id) ON DELETE CASCADE,
    branch_scope TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    rule_id TEXT NOT NULL,
    tool TEXT NOT NULL,
    severity TEXT NOT NULL,
    confidence TEXT NOT NULL,
    category TEXT NOT NULL,
    cwe TEXT[] NOT NULL DEFAULT '{}',
    path TEXT NOT NULL,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    code_flows_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    status TEXT NOT NULL,
    first_seen_sha TEXT NOT NULL,
    last_seen_sha TEXT NOT NULL,
    triage_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    UNIQUE (repo_id, branch_scope, fingerprint)
);

CREATE TABLE IF NOT EXISTS core.scan_findings (
    scan_id UUID NOT NULL REFERENCES core.scans(id) ON DELETE CASCADE,
    finding_id UUID NOT NULL REFERENCES core.findings(id) ON DELETE CASCADE,
    introduced_in TEXT NOT NULL,
    blocking BOOLEAN NOT NULL,
    PRIMARY KEY (scan_id, finding_id)
);

CREATE TABLE IF NOT EXISTS core.fixes (
    id UUID PRIMARY KEY,
    finding_id UUID NOT NULL REFERENCES core.findings(id) ON DELETE CASCADE,
    scan_id UUID NOT NULL REFERENCES core.scans(id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    patch TEXT NOT NULL,
    confidence TEXT NOT NULL,
    verification_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    delivery TEXT NOT NULL,
    status TEXT NOT NULL,
    pr_url TEXT
);

CREATE TABLE IF NOT EXISTS core.policies (
    id UUID PRIMARY KEY,
    scope TEXT NOT NULL,
    tenant_id UUID NOT NULL,
    repo_id UUID REFERENCES core.repositories(id) ON DELETE CASCADE,
    source_sha TEXT NOT NULL,
    yaml TEXT NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS core.ignores (
    id UUID PRIMARY KEY,
    repo_id UUID NOT NULL REFERENCES core.repositories(id) ON DELETE CASCADE,
    rule_id TEXT NOT NULL,
    paths TEXT[] NOT NULL DEFAULT '{}',
    source TEXT NOT NULL,
    reason TEXT NOT NULL,
    created_by TEXT NOT NULL,
    expires_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS core.rule_packs (
    id UUID PRIMARY KEY,
    version TEXT NOT NULL,
    signature TEXT NOT NULL,
    released_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
