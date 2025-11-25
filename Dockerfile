FROM golang:1.24 AS builder

WORKDIR ${GOPATH}/avito-pr-reviews/

COPY go.mod go.sum ./
COPY openapi.yml ./
COPY tools/oapi-codegen.yml ./tools/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY migrations/ ./migrations/

RUN go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.5.1 \
    --config=./tools/oapi-codegen.yml \
    openapi.yml

RUN go build -o /build ./cmd/pr-review-service

RUN cp -r ./migrations /build-migrations

FROM debian:bookworm-slim

WORKDIR /app

RUN apt-get update && apt-get install -y \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /build /app/pr-review-service
COPY --from=builder /build-migrations /app/migrations

EXPOSE 8080

CMD ["/app/pr-review-service"]
