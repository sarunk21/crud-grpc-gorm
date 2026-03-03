# CRUD gRPC GORM Playground

A simple Go microservices playground demonstrating a CRUD application using **gRPC**, **GORM** (with PostgreSQL), and asynchronous event processing with **RabbitMQ**.

## 🚀 Features

- **gRPC API**: Fast and efficient inter-service communication. Includes a `CreateUser` endpoint.
- **Database**: PostgreSQL integration using GORM for easy ORM mapping and auto-migration.
- **Message Broker**: Asynchronous processing using RabbitMQ. When a user is created, a message is published to the `user_created` queue.
- **Background Worker**: A dedicated worker service that consumes messages from RabbitMQ and processes them independently.

## 🛠️ Tech Stack

- **[Go](https://go.dev/)**
- **[gRPC](https://grpc.io/)** & **[Protocol Buffers](https://protobuf.dev/)**
- **[GORM](https://gorm.io/)**
- **[PostgreSQL](https://www.postgresql.org/)**
- **[RabbitMQ](https://www.rabbitmq.com/)**
- **[Docker](https://www.docker.com/)**

## 📂 Project Structure

```text
crud-grpc-gorm/
├── cmd/
│   ├── server/       # Main gRPC server application
│   └── worker/       # Background worker consuming RabbitMQ messages
├── internal/
│   ├── broker/       # RabbitMQ connection and setup
│   ├── database/     # PostgreSQL connection and setup
│   ├── handler/      # gRPC service implementations (e.g., UserHandler)
│   └── model/        # GORM database models
├── proto/            # Protobuf definitions and generated Go code
├── docker-compose.yml # Docker config for PostgreSQL & RabbitMQ
└── go.mod            # Go module dependencies
```

## ⚙️ How to Setup

### Prerequisites

Ensure you have the following installed on your system:
- [Go 1.25+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose

### Step-by-Step Guide

1. **Start Infrastructure Services**
   Run the following command to start PostgreSQL and RabbitMQ containers in the background:
   ```bash
   docker-compose up -d
   ```
   *Note: PostgreSQL will be exposed on port `5433` and RabbitMQ on `5672` (management UI on `15672`).*

2. **Download Go Dependencies**
   ```bash
   go mod tidy
   ```

3. **Run the gRPC Server**
   Start the main server. This will automatically run database migrations (creating the users table) and listen for gRPC connections on port `:50051`.
   ```bash
   go run cmd/server/main.go
   ```

4. **Run the Background Worker**
   In a separate terminal window, start the background worker to listen for `user_created` events from RabbitMQ:
   ```bash
   go run cmd/worker/main.go
   ```

### 🧪 Testing the API
Since this is a gRPC service, you can use tools like [Postman](https://www.postman.com/) (which supports gRPC), [gRPCurl](https://github.com/fullstorydev/grpcurl), or [Evans](https://github.com/ktr0731/evans) to test the endpoints.

Example using `grpcurl`:
```bash
grpcurl -plaintext -d '{"name": "John Doe", "email": "john@example.com"}' localhost:50051 proto.UserService/CreateUser
```
