"""Shared FastAPI application factory to keep service bootstraps DRY."""

from fastapi import APIRouter, FastAPI


def create_service_app(service_name: str, router: APIRouter) -> FastAPI:
    """Create a FastAPI app with a standard /healthz probe and service router."""
    app = FastAPI(title=f"Guardline {service_name}", version="0.1.0")

    @app.get("/healthz", tags=["health"])
    def healthz() -> dict[str, str]:
        return {"service": service_name, "status": "ok"}

    app.include_router(router)
    return app
