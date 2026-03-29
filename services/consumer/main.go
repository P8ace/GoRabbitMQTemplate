package main

import (
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		slog.Error("Error while connecting to rabbitmq", "Error", err.Error())
	}
	defer conn.Close()

	// Get a channel
	ch, err := conn.Channel()
	if err != nil {
		slog.Error("Error while retreving the channel from Rabbitmq", "Error", err.Error())
	}
	defer ch.Close()

	// Declare a new queue
	q, err := ch.QueueDeclare(
		"Hey",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		slog.Error("Error while decaling a queue", "Error", err.Error())
	}

	// Consume messages from the channel
	msgs, err := ch.Consume(
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		slog.Error("Error while consuming message from the channel", "Error", err.Error())
	}

	for msg := range msgs {
		slog.Info("Received a message from the channel", "Message", msg.Body)
	}

}
