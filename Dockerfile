# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/
COPY migrations/ migrations/

ARG TARGETOS
ARG TARGETARCH

RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...


FROM gcr.io/distroless/static-debian13:nonroot AS runtime

WORKDIR /app


FROM runtime AS migrate

COPY --from=builder /out/migrate ./

ENTRYPOINT ["/app/migrate"]


FROM runtime AS internal-api

COPY --from=builder /out/internal-api ./

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --start-interval=1s --retries=3 \
  CMD ["/app/internal-api", "healthcheck"]

ENTRYPOINT ["/app/internal-api"]


FROM runtime AS user-api

COPY --from=builder /out/user-api ./

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --start-interval=1s --retries=3 \
  CMD ["/app/user-api", "healthcheck"]

ENTRYPOINT ["/app/user-api"]
