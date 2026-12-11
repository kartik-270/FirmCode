"""Tenant-scoped JWT authentication and RBAC dependencies for FastAPI."""

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from typing import Callable

import jwt
from fastapi import Depends, HTTPException, status
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer

from apps.mgmt.shared.config import MgmtSettings, get_settings

_bearer = HTTPBearer(auto_error=False)


@dataclass(frozen=True)
class AuthContext:
    """Authenticated caller context bound to a single tenant."""

    user_id: str
    tenant_id: str
    email: str
    role: str


def issue_access_token(ctx: AuthContext, settings: MgmtSettings | None = None) -> str:
    """Mint a signed short-lived JWT containing tenant and role claims."""
    cfg = settings or get_settings()
    now = datetime.now(timezone.utc)
    payload = {
        "sub": ctx.user_id,
        "tenant_id": ctx.tenant_id,
        "email": ctx.email,
        "role": ctx.role,
        "iat": int(now.timestamp()),
        "exp": int((now + timedelta(seconds=cfg.jwt_ttl_seconds)).timestamp()),
    }
    return jwt.encode(payload, cfg.jwt_secret, algorithm=cfg.jwt_algorithm)


def decode_access_token(token: str, settings: MgmtSettings | None = None) -> AuthContext:
    """Validate and decode a bearer JWT into an AuthContext."""
    cfg = settings or get_settings()
    try:
        claims = jwt.decode(token, cfg.jwt_secret, algorithms=[cfg.jwt_algorithm])
    except jwt.PyJWTError as exc:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Invalid or expired bearer token",
        ) from exc

    return AuthContext(
        user_id=str(claims["sub"]),
        tenant_id=str(claims["tenant_id"]),
        email=str(claims.get("email", "")),
        role=str(claims.get("role", "member")),
    )


def require_auth(
    credentials: HTTPAuthorizationCredentials | None = Depends(_bearer),
    settings: MgmtSettings = Depends(get_settings),
) -> AuthContext:
    """FastAPI dependency enforcing a valid bearer JWT."""
    if credentials is None or not credentials.credentials:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Missing bearer token",
        )
    return decode_access_token(credentials.credentials, settings)


def require_role(*allowed_roles: str) -> Callable[[AuthContext], AuthContext]:
    """FastAPI dependency enforcing tenant RBAC role membership."""

    def _checker(ctx: AuthContext = Depends(require_auth)) -> AuthContext:
        if ctx.role not in allowed_roles:
            raise HTTPException(
                status_code=status.HTTP_403_FORBIDDEN,
                detail=f"Role '{ctx.role}' lacks required permissions",
            )
        return ctx

    return _checker
