# Shared multi-stage Dockerfile for FirmCode Go services
# Build from repository root:
#   docker build -f docker/go-service.Dockerfile --build-arg SERVICE_NAME=review_service .
FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.work ./
COPY engine/go.mod engine/
COPY providers/go.mod providers/
COPY apps/webhook_service/go.mod apps/webhook_service/
COPY apps/review_service/go.mod apps/review_service/
COPY apps/review_workers/go.mod apps/review_workers/
COPY apps/llm_service/go.mod apps/llm_service/

COPY engine/ engine/
COPY providers/ providers/
COPY apps/webhook_service/ apps/webhook_service/
COPY apps/review_service/ apps/review_service/
COPY apps/review_workers/ apps/review_workers/
COPY apps/llm_service/ apps/llm_service/

ARG SERVICE_NAME=review_service
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service "./apps/${SERVICE_NAME}"

FROM alpine:3.21 AS runtime
RUN adduser -D -u 10001 firmcode
WORKDIR /app

COPY --from=builder /out/service /usr/local/bin/service
USER firmcode
ENTRYPOINT ["/usr/local/bin/service"]
