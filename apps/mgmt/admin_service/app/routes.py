"""Admin service routes (installations, repos, read-only policy preview, dry-run)."""

import json
import pathlib
from typing import Any

from fastapi import APIRouter, Depends, HTTPException, status
import jsonschema
from pydantic import BaseModel
import yaml

from apps.mgmt.shared.auth import AuthContext, require_auth
from apps.mgmt.shared.store import MgmtStore, get_store

router = APIRouter(prefix="/api/v1/admin", tags=["admin"])

_POLICY_SCHEMA_PATH = (
    pathlib.Path(__file__).resolve().parents[4] / "packages" / "schema" / "policy.schema.json"
)


class PolicyDryRunRequest(BaseModel):
    yaml_content: str


def _load_policy_schema() -> dict[str, Any]:
    return json.loads(_POLICY_SCHEMA_PATH.read_text(encoding="utf-8"))


@router.get("/installations")
def list_installations(
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """List connected VCS installations scoped to the authenticated tenant."""
    return {"items": store.installations.get(ctx.tenant_id, [])}


@router.get("/repos")
def list_repositories(
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """List repositories scoped to the authenticated tenant."""
    return {"items": store.repositories.get(ctx.tenant_id, [])}


@router.get("/repos/{repo_id}/policy")
def get_policy_snapshot(
    repo_id: str,
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """Read-only snapshot of Git-managed firmcode.yml (policy updates are GitHub-only)."""
    policy = store.policies.get((ctx.tenant_id, repo_id))
    if policy is None:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Repository policy not found")
    return {
        "repo_id": repo_id,
        "editable_in_admin": False,
        "source_sha": policy["source_sha"],
        "yaml": policy["yaml"],
    }


@router.post("/repos/{repo_id}/policy/dry-run")
def dry_run_policy(
    repo_id: str,
    body: PolicyDryRunRequest,
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """Validate proposed firmcode.yml and simulate blocking/warning impact without saving."""
    try:
        parsed = yaml.safe_load(body.yaml_content)
        if not isinstance(parsed, dict):
            raise ValueError("Policy document must be a YAML mapping")
        jsonschema.validate(instance=parsed, schema=_load_policy_schema())
    except (yaml.YAMLError, jsonschema.ValidationError, ValueError) as exc:
        raise HTTPException(
            status_code=422,
            detail=f"Invalid firmcode.yml policy: {exc}",
        ) from exc

    gate = parsed.get("severity_gate", {})
    block_on = set(gate.get("block_on", []))
    warn_on = set(gate.get("warn_on", []))
    findings = store.historical_findings.get((ctx.tenant_id, repo_id), [])

    would_block = sum(1 for f in findings if f["severity"] in block_on)
    would_warn = sum(1 for f in findings if f["severity"] in warn_on and f["severity"] not in block_on)

    return {
        "repo_id": repo_id,
        "valid": True,
        "persisted": False,
        "evaluated_findings": len(findings),
        "would_block": would_block,
        "would_warn": would_warn,
    }
