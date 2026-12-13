FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY services/ledger/go.mod services/ledger/go.sum ./services/ledger/
COPY services/gateway/go.mod services/gateway/go.sum ./services/gateway/
WORKDIR /src/services/gateway
RUN go mod download
COPY services /src/services
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/gateway .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth ./cmd/auth

FROM alpine:3.23 AS runner
WORKDIR /app
COPY --from=builder /out/ ./
USER 65532:65532
EXPOSE 8080
CMD ["./gateway"]
