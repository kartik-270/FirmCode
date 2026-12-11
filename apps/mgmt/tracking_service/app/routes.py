"""Tracking service routes (posture/MTTR analytics and local CLI/hook telemetry ingest)."""

from typing import Any

from fastapi import APIRouter, Depends, HTTPException, status
from pydantic import BaseModel, Field

from apps.mgmt.shared.auth import AuthContext, require_auth
from apps.mgmt.shared.store import MgmtStore, get_store

router = APIRouter(prefix="/api/v1/analytics", tags=["analytics"])

_FORBIDDEN_SOURCE_KEYS = {"source_code", "code", "snippet", "file_content", "raw_diff"}


class LocalIngestPayload(BaseModel):
    model_config = {"extra": "allow"}

    repo: str
    command: str
    hook_bypassed: bool = False
    finding_counts: dict[str, int] = Field(default_factory=dict)
    duration_ms: int = Field(default=0, ge=0)


def _contains_forbidden_source_fields(data: Any) -> bool:
    if isinstance(data, dict):
        for key, val in data.items():
            if str(key).lower() in _FORBIDDEN_SOURCE_KEYS:
                return True
            if _contains_forbidden_source_fields(val):
                return True
    elif isinstance(data, list):
        return any(_contains_forbidden_source_fields(item) for item in data)
    return False


@router.get("/posture")
def posture_summary(
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """Return tenant posture metrics, scan counts, and hook bypass totals."""
    events = store.local_events.get(ctx.tenant_id, [])
    bypasses = sum(1 for e in events if e.get("hook_bypassed"))
    return {
        "tenant_id": ctx.tenant_id,
        "local_scans_recorded": len(events),
        "hook_bypasses": bypasses,
        "repositories_tracked": len(store.repositories.get(ctx.tenant_id, [])),
    }


@router.post("/local-ingest", status_code=status.HTTP_202_ACCEPTED)
def ingest_local_telemetry(
    body: LocalIngestPayload,
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, str]:
    """Record local scan metadata and hook bypasses while rejecting raw source code."""
    raw_dict = body.model_dump()
    if _contains_forbidden_source_fields(raw_dict):
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail="Local telemetry must not contain raw source code or snippets",
        )
    store.local_events.setdefault(ctx.tenant_id, []).append(raw_dict)
    return {"status": "accepted"}
