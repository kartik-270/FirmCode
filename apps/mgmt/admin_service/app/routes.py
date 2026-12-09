"""Admin service routes (installations, repos, read-only policy preview, audit logs)."""

from fastapi import APIRouter

router = APIRouter(prefix="/api/v1/admin", tags=["admin"])


@router.get("/installations")
def list_installations() -> dict[str, str]:
    """List connected VCS installations for the active tenant."""
    return {"status": "not_implemented"}


@router.get("/repos/{repo_id}/policy")
def get_policy_snapshot(repo_id: str) -> dict[str, str]:
    """Read-only snapshot of Git-managed guardline.yml (updates happen via GitHub PRs only)."""
    return {"status": "not_implemented", "repo_id": repo_id}


@router.post("/repos/{repo_id}/policy/dry-run")
def dry_run_policy(repo_id: str) -> dict[str, str]:
    """Simulate proposed guardline.yml changes against recent PR history."""
    return {"status": "not_implemented", "repo_id": repo_id}
