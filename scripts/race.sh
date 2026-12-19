#!/bin/sh
set -eu
apk add --no-cache build-base >/dev/null
cd services/ledger
go test -race ./...
cd ../gateway
go test -short -race ./...
