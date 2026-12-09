"""FastAPI entrypoint for auth_service."""

from apps.mgmt.auth_service.app.routes import router
from apps.mgmt.shared.app_factory import create_service_app

app = create_service_app("auth_service", router)
