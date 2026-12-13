FROM golang:1.27-alpine AS builder
WORKDIR /src/services/ledger
COPY services/ledger/go.mod services/ledger/go.sum ./
RUN go mod download
COPY services/ledger ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ledger ./cmd/ledger

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/goose ./cmd/goose

FROM alpine:3.23 AS runner
WORKDIR /app
COPY --from=builder /out/ ./
COPY services/ledger/migrations ./migrations
USER 65532:65532
CMD ["./ledger"]
