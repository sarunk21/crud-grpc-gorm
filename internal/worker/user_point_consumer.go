package worker

import (
	"encoding/json"
	"fmt"
	"log"

	"crud-grpc-gorm/internal/model"

	"github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type UserWorker struct {
	db *gorm.DB
	ch *amqp091.Channel
}

func NewUserWorker(db *gorm.DB, ch *amqp091.Channel) *UserWorker {
	return &UserWorker{
		db: db,
		ch: ch,
	}
}

func (w *UserWorker) StartConsuming() error {
	msgs, err := w.ch.Consume(
		"user_created",
		"",
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return err
	}

	log.Println("Worker listening for messages on 'user_created'...")

	go func() {
		for msg := range msgs {
			w.processMessage(msg.Body)
		}
	}()

	return nil
}

func (w *UserWorker) processMessage(body []byte) {
	fmt.Println("Processing:", string(body))

	var data map[string]uint
	if err := json.Unmarshal(body, &data); err != nil {
		log.Println("Error decoding message:", err)
		return
	}
	userID := data["user_id"]

	userPoint := model.UserPoint{UserID: userID}
	if err := w.db.Create(&userPoint).Error; err != nil {
		log.Println("Error creating user point:", err)
	} else {
		fmt.Printf("Successfully initialized 0 points for User %d\n", userID)
	}
	fmt.Println("Done:", string(body))
}
