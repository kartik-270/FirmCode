"""Payment service routes (Stripe subscriptions, usage counters, plan limits)."""

from fastapi import APIRouter

router = APIRouter(prefix="/api/v1/billing", tags=["billing"])


@router.post("/webhooks/stripe")
def stripe_webhook() -> dict[str, str]:
    """Receive Stripe subscription lifecycle events (activated in Phase 7)."""
    return {"status": "not_implemented"}


@router.get("/usage")
def get_usage() -> dict[str, str]:
    """Return current tenant plan usage counters."""
    return {"status": "not_implemented"}
