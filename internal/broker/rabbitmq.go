package broker

import (
	"os"

	"github.com/rabbitmq/amqp091-go"
)

func NewRabbit() (*amqp091.Channel, error) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}
	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	_, err = ch.QueueDeclare(
		"user_created",
		true,
		false,
		false,
		false,
		nil,
	)

	return ch, err
}
