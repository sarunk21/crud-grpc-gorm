package main

import (
	"log"

	"crud-grpc-gorm/internal/di"
	"crud-grpc-gorm/internal/model"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	serverApp, err := di.InitializeServer()
	if err != nil {
		log.Fatal("Failed to initialize server:", err)
	}

	// Auto migrate
	serverApp.DB().AutoMigrate(&model.User{}, &model.UserPoint{})

	if err := serverApp.Start(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
