"""FastAPI entrypoint for admin_service."""

from apps.mgmt.admin_service.app.routes import router
from apps.mgmt.shared.app_factory import create_service_app

app = create_service_app("admin_service", router)
