# Shared Dockerfile for Guardline FastAPI Management Plane services
# Build from repository root:
#   docker build -f apps/mgmt/Dockerfile --build-arg SERVICE_NAME=auth_service --build-arg PORT=8001 .
FROM python:3.12-slim AS runtime

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PYTHONPATH=/app

WORKDIR /app

RUN pip install --no-cache-dir fastapi==0.115.6 "uvicorn[standard]==0.32.1" pydantic-settings==2.6.1 sqlalchemy==2.0.36 "psycopg[binary]==3.2.3" httpx==0.28.1

COPY apps/__init__.py apps/__init__.py
COPY apps/mgmt/ apps/mgmt/

RUN useradd -r -u 10001 guardline
USER guardline

ARG SERVICE_NAME=auth_service
ARG PORT=8001
ENV SERVICE_NAME=${SERVICE_NAME}
ENV PORT=${PORT}

CMD ["sh", "-c", "uvicorn apps.mgmt.${SERVICE_NAME}.app.main:app --host 0.0.0.0 --port ${PORT}"]
