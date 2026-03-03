package main

import (
	"fmt"
	"log"
	"time"

	"crud-grpc-gorm/internal/broker"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	ch, err := broker.NewRabbit()
	if err != nil {
		log.Fatal(err)
	}

	msgs, _ := ch.Consume(
		"user_created",
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	log.Println("Worker listening...")

	for msg := range msgs {
		go func(m string) {
			fmt.Println("Processing:", m)
			time.Sleep(2 * time.Second)
			fmt.Println("Done:", m)
		}(string(msg.Body))
	}
}
