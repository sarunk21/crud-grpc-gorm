.PHONY: wire run-server run-worker copy-env tidy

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
