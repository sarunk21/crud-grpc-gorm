package main

import (
	"log"

	"crud-grpc-gorm/internal/di"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	workerApp, err := di.InitializeWorker()
	if err != nil {
		log.Fatal("Failed to initialize worker:", err)
	}

	if err := workerApp.Start(); err != nil {
		log.Fatal("Worker failed:", err)
	}
}
