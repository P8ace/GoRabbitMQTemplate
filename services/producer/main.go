package main

import (
	"context"
	"log/slog"
	"time"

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

	// Declare a new queue/topic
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

	// Publish a message with the queue/topic on the channel
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	body := "Producer says heyyyy!!!"
	err = ch.PublishWithContext(
		ctx,
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(body),
		},
	)
	if err != nil {
		slog.Error("Failed to publish a message", "Error", err.Error())
	}

	slog.Info("Published a message", "Message", body)

}
