"""Tracking service routes (posture/MTTR analytics and local CLI/hook telemetry ingest)."""

from fastapi import APIRouter

router = APIRouter(prefix="/api/v1/analytics", tags=["analytics"])


@router.get("/posture")
def posture_summary() -> dict[str, str]:
    """Return repository posture score, MTTR, and tier latency trends."""
    return {"status": "not_implemented"}


@router.post("/local-ingest")
def ingest_local_telemetry() -> dict[str, str]:
    """Accept optional local scan metadata and hook bypass events (never raw source code)."""
    return {"status": "not_implemented"}
