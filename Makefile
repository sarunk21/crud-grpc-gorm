.PHONY: wire run-server run-worker copy-env tidy proto

PROTO_FILES := $(wildcard proto/*/*.proto)

# Generate gRPC code from proto files
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       $(PROTO_FILES)

# Initialize or generate wire dependency injection
wire:
	cd internal/di && wire

# Start the gRPC Server
run-server:
	go run cmd/server/main.go

# Start the RabbitMQ Worker
run-worker:
	go run cmd/worker/main.go

# Copy env sample to env if not exists
copy-env:
	IF NOT EXIST .env copy .env.sample .env

# Run go mod tidy
tidy:
	go mod tidy
