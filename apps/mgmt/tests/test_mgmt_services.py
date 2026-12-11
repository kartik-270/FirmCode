"""Integration tests for all 4 FastAPI SaaS Management Plane services."""

import hashlib
import hmac
import json
import sys
import pathlib

from fastapi.testclient import TestClient
import pytest

ROOT = pathlib.Path(__file__).resolve().parents[3]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from apps.mgmt.admin_service.app.main import app as admin_app
from apps.mgmt.auth_service.app.main import app as auth_app
from apps.mgmt.payment_service.app.main import app as payment_app
from apps.mgmt.shared.auth import AuthContext, issue_access_token
from apps.mgmt.shared.config import get_settings
from apps.mgmt.shared.store import get_store
from apps.mgmt.tracking_service.app.main import app as tracking_app


@pytest.fixture(autouse=True)
def reset_store():
    get_store().seed_defaults()


def _auth_header(role: str = "admin", tenant_id: str = "ten_demo") -> dict[str, str]:
    token = issue_access_token(
        AuthContext(user_id="usr_1", tenant_id=tenant_id, email="dev@firmcode.dev", role=role)
    )
    return {"Authorization": f"Bearer {token}"}


def test_healthz_probes():
    for app, name in (
        (auth_app, "auth_service"),
        (admin_app, "admin_service"),
        (payment_app, "payment_service"),
        (tracking_app, "tracking_service"),
    ):
        resp = TestClient(app).get("/healthz")
        assert resp.status_code == 200
        assert resp.json() == {"service": name, "status": "ok"}


def test_auth_device_flow_and_rbac():
    client = TestClient(auth_app)

    # Unauthenticated /me is rejected
    assert client.get("/api/v1/auth/me").status_code == 401

    # Start device flow
    dev_resp = client.post("/api/v1/auth/device")
    assert dev_resp.status_code == 200
    dev = dev_resp.json()
    assert dev["device_code"]
    assert dev["user_code"]

    # Pending before approval
    pending = client.post("/api/v1/auth/device/token", json={"device_code": dev["device_code"]})
    assert pending.status_code == 428

    # Approve as signed-in user and exchange for token
    approve = client.post(
        "/api/v1/auth/device/approve",
        json={"user_code": dev["user_code"]},
        headers=_auth_header(role="member"),
    )
    assert approve.status_code == 200

    token_resp = client.post("/api/v1/auth/device/token", json={"device_code": dev["device_code"]})
    assert token_resp.status_code == 200
    cli_token = token_resp.json()["access_token"]

    me = client.get("/api/v1/auth/me", headers={"Authorization": f"Bearer {cli_token}"})
    assert me.status_code == 200
    assert me.json()["tenant_id"] == "ten_demo"

    # Member cannot mint admin API keys; admin can
    assert (
        client.post(
            "/api/v1/auth/api-keys",
            json={"scopes": ["scans:read"]},
            headers=_auth_header(role="member"),
        ).status_code
        == 403
    )
    key_resp = client.post(
        "/api/v1/auth/api-keys",
        json={"scopes": ["scans:read"]},
        headers=_auth_header(role="admin"),
    )
    assert key_resp.status_code == 201
    assert key_resp.json()["token"].startswith("fc_live_")


def test_admin_policy_is_read_only_and_dry_run_validates():
    client = TestClient(admin_app)

    # PUT must not exist (Git-only policy updates)
    put_resp = client.put(
        "/api/v1/admin/repos/repo_demo/policy",
        json={"yaml": "version: 1"},
        headers=_auth_header(),
    )
    assert put_resp.status_code == 405

    # Read-only GET succeeds for tenant, 404 for another tenant
    get_resp = client.get("/api/v1/admin/repos/repo_demo/policy", headers=_auth_header())
    assert get_resp.status_code == 200
    assert get_resp.json()["editable_in_admin"] is False
    assert (
        client.get(
            "/api/v1/admin/repos/repo_demo/policy",
            headers=_auth_header(tenant_id="ten_other"),
        ).status_code
        == 404
    )

    # Dry-run simulates impact
    dry_run = client.post(
        "/api/v1/admin/repos/repo_demo/policy/dry-run",
        json={"yaml_content": "version: 1\nseverity_gate:\n  block_on: [critical, high]\n  warn_on: [medium]\n"},
        headers=_auth_header(),
    )
    assert dry_run.status_code == 200
    assert dry_run.json()["would_block"] == 2
    assert dry_run.json()["would_warn"] == 1
    assert dry_run.json()["persisted"] is False

    # Invalid policy rejected with 422
    bad_dry_run = client.post(
        "/api/v1/admin/repos/repo_demo/policy/dry-run",
        json={"yaml_content": "version: 99\n"},
        headers=_auth_header(),
    )
    assert bad_dry_run.status_code == 422


def test_payment_stripe_signature_and_usage():
    client = TestClient(payment_app)
    usage = client.get("/api/v1/billing/usage", headers=_auth_header())
    assert usage.status_code == 200
    assert usage.json()["plan"] == "free"

    payload = json.dumps({"tenant_id": "ten_demo", "plan": "pro"}).encode("utf-8")
    assert client.post("/api/v1/billing/webhooks/stripe", content=payload).status_code == 401

    secret = get_settings().stripe_webhook_secret.encode("utf-8")
    ts = "1733900000"
    sig = hmac.new(secret, f"{ts}.".encode("utf-8") + payload, hashlib.sha256).hexdigest()
    ok = client.post(
        "/api/v1/billing/webhooks/stripe",
        content=payload,
        headers={"Stripe-Signature": f"t={ts},v1={sig}"},
    )
    assert ok.status_code == 200

    updated = client.get("/api/v1/billing/usage", headers=_auth_header())
    assert updated.json()["plan"] == "pro"


def test_tracking_local_ingest_forbids_source_code():
    client = TestClient(tracking_app)

    bad = client.post(
        "/api/v1/analytics/local-ingest",
        json={"repo": "kartik-270/FirmCode", "command": "scan", "source_code": "print('secret')"},
        headers=_auth_header(),
    )
    assert bad.status_code == 400

    ok = client.post(
        "/api/v1/analytics/local-ingest",
        json={
            "repo": "kartik-270/FirmCode",
            "command": "scan --staged",
            "hook_bypassed": True,
            "finding_counts": {"high": 1},
            "duration_ms": 420,
        },
        headers=_auth_header(),
    )
    assert ok.status_code == 202

    posture = client.get("/api/v1/analytics/posture", headers=_auth_header())
    assert posture.status_code == 200
    assert posture.json()["local_scans_recorded"] == 1
    assert posture.json()["hook_bypasses"] == 1
