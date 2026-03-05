//go:build wireinject
// +build wireinject

package di

import (
	"crud-grpc-gorm/internal/broker"
	"crud-grpc-gorm/internal/database"
	"crud-grpc-gorm/internal/handler"
	"crud-grpc-gorm/internal/server"
	"crud-grpc-gorm/internal/worker"

	"github.com/google/wire"
)

// InitializeServer initializes the gRPC server and all its dependencies.
func InitializeServer() (*server.GRPCServer, error) {
	wire.Build(
		database.NewPostgres,
		broker.NewRabbit,
		handler.NewUserHandler,
		handler.NewRewardHandler,
		server.NewGRPCServer,
	)
	return &server.GRPCServer{}, nil
}

// InitializeWorker initializes the RabbitMQ worker and all its dependencies.
func InitializeWorker() (*worker.Server, error) {
	wire.Build(
		database.NewPostgres,
		broker.NewRabbit,
		worker.NewUserWorker,
		worker.NewEmailWorker,
		worker.NewServer,
	)
	return &worker.Server{}, nil
}
