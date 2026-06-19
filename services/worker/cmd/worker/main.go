package main

import (
	"log"
	"os"

	"worker/internal/consumer"
	"worker/internal/rabbitsetup"
	"worker/internal/store"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	rabbitURL := os.Getenv("RABBIT_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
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

	if err := rabbitsetup.DeclareQueues(ch); err != nil {
		log.Fatalf("queue declare error: %v", err)
	}

	processedStore := store.NewProcessedStore()
	jobConsumer := consumer.NewJobConsumer(ch, processedStore)

	log.Println("worker connected to RabbitMQ")
	log.Println("rabbit url:", rabbitURL)
	log.Println("main queue:", rabbitsetup.TaskJobsQueue)
	log.Println("dlq:", rabbitsetup.TaskJobsDLQ)

	if err := jobConsumer.Consume(); err != nil {
		log.Fatalf("consumer error: %v", err)
	}
}
