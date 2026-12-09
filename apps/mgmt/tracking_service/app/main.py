"""FastAPI entrypoint for tracking_service."""

from apps.mgmt.shared.app_factory import create_service_app
from apps.mgmt.tracking_service.app.routes import router

app = create_service_app("tracking_service", router)
