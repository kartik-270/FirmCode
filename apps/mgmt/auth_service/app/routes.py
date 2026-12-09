"""Auth service routes (OAuth, sessions, CLI device-code flow, RBAC)."""

from fastapi import APIRouter

router = APIRouter(prefix="/api/v1/auth", tags=["auth"])


@router.post("/device")
def start_device_flow() -> dict[str, str]:
    """Initiate OAuth device-code flow for guardline login."""
    return {"status": "not_implemented", "flow": "device_code"}


@router.get("/me")
def current_user() -> dict[str, str]:
    """Return authenticated user profile and tenant roles."""
    return {"status": "not_implemented"}
