package main

import (
	"log"
	"net"
	"os"

	"crud-grpc-gorm/internal/broker"
	"crud-grpc-gorm/internal/database"
	"crud-grpc-gorm/internal/handler"
	"crud-grpc-gorm/internal/model"
	"crud-grpc-gorm/proto"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	db, err := database.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}

	// Auto migrate
	db.AutoMigrate(&model.User{})

	ch, err := broker.NewRabbit()
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}
	lis, _ := net.Listen("tcp", ":"+port)

	grpcServer := grpc.NewServer()

	userHandler := &handler.UserHandler{
		DB: db,
		Ch: ch,
	}

	proto.RegisterUserServiceServer(grpcServer, userHandler)
	reflection.Register(grpcServer)

	log.Println("Server running on :" + port)
	grpcServer.Serve(lis)
}
