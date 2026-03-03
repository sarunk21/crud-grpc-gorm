package worker

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type EmailWorker struct {
	db *gorm.DB
	ch *amqp091.Channel
}

func NewEmailWorker(db *gorm.DB, ch *amqp091.Channel) *EmailWorker {
	return &EmailWorker{
		db: db,
		ch: ch,
	}
}

func (w *EmailWorker) StartConsuming() error {
	msgs, err := w.ch.Consume(
		"send_email_queue",
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Println("Worker listening for messages on 'send_email_queue'...")

	go func() {
		for msg := range msgs {
			log.Println("Pura-puranya ngirim email:", string(msg.Body))
		}
	}()

	return nil
}
