"""FastAPI entrypoint for payment_service."""

from apps.mgmt.payment_service.app.routes import router
from apps.mgmt.shared.app_factory import create_service_app

app = create_service_app("payment_service", router)
