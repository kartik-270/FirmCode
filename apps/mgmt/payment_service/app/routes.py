"""Payment service routes (Stripe subscriptions, usage counters, plan limits)."""

import hashlib
import hmac

from fastapi import APIRouter, Depends, Header, HTTPException, Request, status

from apps.mgmt.shared.auth import AuthContext, require_auth
from apps.mgmt.shared.config import MgmtSettings, get_settings
from apps.mgmt.shared.store import MgmtStore, get_store

router = APIRouter(prefix="/api/v1/billing", tags=["billing"])


def _verify_stripe_signature(payload: bytes, sig_header: str | None, secret: str) -> bool:
    if not sig_header:
        return False
    parts = dict(item.split("=", 1) for item in sig_header.split(",") if "=" in item)
    timestamp = parts.get("t")
    signature = parts.get("v1")
    if not timestamp or not signature:
        return False
    signed_payload = f"{timestamp}.".encode("utf-8") + payload
    expected = hmac.new(secret.encode("utf-8"), signed_payload, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, signature)


@router.post("/webhooks/stripe")
async def stripe_webhook(
    request: Request,
    stripe_signature: str | None = Header(default=None, alias="Stripe-Signature"),
    settings: MgmtSettings = Depends(get_settings),
    store: MgmtStore = Depends(get_store),
) -> dict[str, str]:
    """Verify signed Stripe webhook events and update tenant plan state."""
    raw = await request.body()
    if not _verify_stripe_signature(raw, stripe_signature, settings.stripe_webhook_secret):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="Invalid Stripe signature")

    event = await request.json()
    tenant_id = event.get("tenant_id")
    new_plan = event.get("plan")
    if tenant_id and new_plan and tenant_id in store.usage:
        store.usage[tenant_id]["plan"] = str(new_plan)

    return {"status": "processed"}


@router.get("/usage")
def get_usage(
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """Return current tenant plan and usage counters."""
    counters = store.usage.get(
        ctx.tenant_id,
        {"plan": "free", "scans_count": 0, "llm_tokens_used": 0, "fix_prs_count": 0},
    )
    return {"tenant_id": ctx.tenant_id, **counters}
