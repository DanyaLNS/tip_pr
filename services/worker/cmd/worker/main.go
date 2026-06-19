package main

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
	"worker/internal/consumer"
)

func main() {
	rabbitURL := os.Getenv("RABBIT_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	queueName := os.Getenv("QUEUE_NAME")
	if queueName == "" {
		queueName = "task_events"
	}

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("rabbit connect error: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("channel error: %v", err)
	}
	defer ch.Close()

	taskConsumer := consumer.NewTaskConsumer(ch, queueName)

	log.Println("worker connected to RabbitMQ")
	log.Println("rabbit url:", rabbitURL)
	log.Println("queue name:", queueName)

	if err := taskConsumer.Consume(); err != nil {
		log.Fatalf("consumer error: %v", err)
	}
}
