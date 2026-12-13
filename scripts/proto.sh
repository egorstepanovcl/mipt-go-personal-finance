#!/bin/sh
set -eu
apk add --no-cache protobuf protobuf-dev
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
for service in ledger gateway; do
 protoc -I proto -I /usr/include --go_out=services/$service --go_opt=paths=source_relative --go_opt=Mledger/v1/ledger.proto=$service/ledger/v1 --go-grpc_out=services/$service --go-grpc_opt=paths=source_relative --go-grpc_opt=Mledger/v1/ledger.proto=$service/ledger/v1 proto/ledger/v1/ledger.proto
done
