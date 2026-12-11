"""In-memory tenant-scoped store interface for Phase 0/2 management services.

Designed with explicit tenant filtering on every lookup so it maps directly to
PostgreSQL mgmt.* tables with Row-Level Security in production.
"""

from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone
import hashlib
import secrets
from threading import Lock
from typing import Any


@dataclass
class DeviceAuthRecord:
    device_code: str
    user_code: str
    expires_at: datetime
    status: str = "pending"  # pending | approved | consumed
    user_id: str | None = None
    tenant_id: str | None = None
    email: str | None = None
    role: str | None = None


@dataclass
class MgmtStore:
    """Thread-safe store holding tenant-scoped management state."""

    _lock: Lock = field(default_factory=Lock)
    device_codes: dict[str, DeviceAuthRecord] = field(default_factory=dict)
    api_keys: dict[str, list[dict[str, Any]]] = field(default_factory=dict)
    installations: dict[str, list[dict[str, Any]]] = field(default_factory=dict)
    repositories: dict[str, list[dict[str, Any]]] = field(default_factory=dict)
    policies: dict[tuple[str, str], dict[str, Any]] = field(default_factory=dict)
    usage: dict[str, dict[str, Any]] = field(default_factory=dict)
    local_events: dict[str, list[dict[str, Any]]] = field(default_factory=dict)
    historical_findings: dict[tuple[str, str], list[dict[str, str]]] = field(default_factory=dict)

    def seed_defaults(self) -> None:
        """Populate minimal deterministic fixture data for local dev and tests."""
        with self._lock:
            self.device_codes.clear()
            self.api_keys.clear()
            self.local_events.clear()
            self.installations = {
                "ten_demo": [
                    {
                        "id": "inst_1",
                        "provider": "github",
                        "external_installation_id": "99001",
                        "status": "active",
                    }
                ]
            }
            self.repositories = {
                "ten_demo": [
                    {
                        "id": "repo_demo",
                        "installation_id": "inst_1",
                        "full_name": "kartik-270/FirmCode",
                        "default_branch": "main",
                        "policy_source_sha": "abc1234",
                    }
                ]
            }
            self.policies = {
                ("ten_demo", "repo_demo"): {
                    "source_sha": "abc1234",
                    "yaml": "version: 1\nseverity_gate:\n  block_on: [critical, high]\n  warn_on: [medium]\n",
                }
            }
            self.usage = {
                "ten_demo": {
                    "plan": "free",
                    "scans_count": 12,
                    "llm_tokens_used": 4500,
                    "fix_prs_count": 2,
                }
            }
            self.historical_findings = {
                ("ten_demo", "repo_demo"): [
                    {"id": "f1", "severity": "critical"},
                    {"id": "f2", "severity": "high"},
                    {"id": "f3", "severity": "medium"},
                    {"id": "f4", "severity": "low"},
                ]
            }

    def create_device_code(self, ttl_seconds: int = 600) -> DeviceAuthRecord:
        with self._lock:
            rec = DeviceAuthRecord(
                device_code=secrets.token_urlsafe(24),
                user_code=f"{secrets.token_hex(2).upper()}-{secrets.token_hex(2).upper()}",
                expires_at=datetime.now(timezone.utc) + timedelta(seconds=ttl_seconds),
            )
            self.device_codes[rec.device_code] = rec
            return rec

    def approve_device_code(
        self, user_code: str, user_id: str, tenant_id: str, email: str, role: str
    ) -> DeviceAuthRecord | None:
        with self._lock:
            for rec in self.device_codes.values():
                if rec.user_code == user_code and rec.status == "pending":
                    rec.status = "approved"
                    rec.user_id = user_id
                    rec.tenant_id = tenant_id
                    rec.email = email
                    rec.role = role
                    return rec
            return None

    def consume_device_code(self, device_code: str) -> tuple[str, DeviceAuthRecord | None]:
        with self._lock:
            rec = self.device_codes.get(device_code)
            if rec is None:
                return "not_found", None
            if datetime.now(timezone.utc) > rec.expires_at:
                return "expired", None
            if rec.status == "pending":
                return "pending", rec
            if rec.status == "consumed":
                return "consumed", None
            rec.status = "consumed"
            return "approved", rec

    def create_api_key(self, tenant_id: str, user_id: str, scopes: list[str]) -> dict[str, Any]:
        plaintext = f"fc_live_{secrets.token_urlsafe(24)}"
        key_hash = hashlib.sha256(plaintext.encode("utf-8")).hexdigest()
        record = {
            "id": f"key_{secrets.token_hex(6)}",
            "user_id": user_id,
            "scopes": scopes,
            "key_hash": key_hash,
            "created_at": datetime.now(timezone.utc).isoformat(),
        }
        with self._lock:
            self.api_keys.setdefault(tenant_id, []).append(record)
        return {"id": record["id"], "token": plaintext, "scopes": scopes}


_STORE = MgmtStore()
_STORE.seed_defaults()


def get_store() -> MgmtStore:
    """Return singleton management plane store."""
    return _STORE
