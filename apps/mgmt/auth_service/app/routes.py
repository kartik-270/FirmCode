"""Auth service routes (OAuth, sessions, CLI device-code flow, API keys, RBAC)."""

from fastapi import APIRouter, Depends, HTTPException, status
from pydantic import BaseModel, Field

from apps.mgmt.shared.auth import AuthContext, issue_access_token, require_auth, require_role
from apps.mgmt.shared.config import MgmtSettings, get_settings
from apps.mgmt.shared.store import MgmtStore, get_store

router = APIRouter(prefix="/api/v1/auth", tags=["auth"])


class DeviceApproveRequest(BaseModel):
    user_code: str


class DeviceTokenRequest(BaseModel):
    device_code: str


class CreateAPIKeyRequest(BaseModel):
    scopes: list[str] = Field(default_factory=lambda: ["scans:read", "scans:write"])


@router.post("/device")
def start_device_flow(
    settings: MgmtSettings = Depends(get_settings),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """Initiate OAuth device-code flow for firmcode login."""
    rec = store.create_device_code()
    return {
        "device_code": rec.device_code,
        "user_code": rec.user_code,
        "verification_uri": settings.device_verification_uri,
        "expires_in": 600,
    }


@router.post("/device/approve")
def approve_device_code(
    body: DeviceApproveRequest,
    ctx: AuthContext = Depends(require_auth),
    store: MgmtStore = Depends(get_store),
) -> dict[str, str]:
    """Approve a pending CLI device code as the currently signed-in user."""
    rec = store.approve_device_code(
        user_code=body.user_code,
        user_id=ctx.user_id,
        tenant_id=ctx.tenant_id,
        email=ctx.email,
        role=ctx.role,
    )
    if rec is None:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail="Pending user_code not found",
        )
    return {"status": "approved", "user_code": rec.user_code}


@router.post("/device/token")
def exchange_device_token(
    body: DeviceTokenRequest,
    settings: MgmtSettings = Depends(get_settings),
    store: MgmtStore = Depends(get_store),
) -> dict[str, str]:
    """Exchange an approved device_code for a tenant-scoped JWT."""
    state, rec = store.consume_device_code(body.device_code)
    if state == "pending":
        raise HTTPException(
            status_code=status.HTTP_428_PRECONDITION_REQUIRED,
            detail="authorization_pending",
        )
    if state != "approved" or rec is None or not rec.user_id or not rec.tenant_id:
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail=f"Device code cannot be exchanged ({state})",
        )

    token = issue_access_token(
        AuthContext(
            user_id=rec.user_id,
            tenant_id=rec.tenant_id,
            email=rec.email or "",
            role=rec.role or "member",
        ),
        settings,
    )
    return {"access_token": token, "token_type": "bearer"}


@router.get("/me")
def current_user(ctx: AuthContext = Depends(require_auth)) -> dict[str, str]:
    """Return authenticated user profile and tenant RBAC role."""
    return {
        "user_id": ctx.user_id,
        "tenant_id": ctx.tenant_id,
        "email": ctx.email,
        "role": ctx.role,
    }


@router.post("/api-keys", status_code=status.HTTP_201_CREATED)
def create_api_key(
    body: CreateAPIKeyRequest,
    ctx: AuthContext = Depends(require_role("owner", "admin")),
    store: MgmtStore = Depends(get_store),
) -> dict[str, object]:
    """Create a tenant- and user-scoped API key (admin/owner only)."""
    return store.create_api_key(ctx.tenant_id, ctx.user_id, body.scopes)
