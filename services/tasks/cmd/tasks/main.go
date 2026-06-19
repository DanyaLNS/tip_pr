package main

import (
	"log"
	"net/http"
	"os"

	"tasks/internal/amqpclient"
	"tasks/internal/httpapi"
	"tasks/internal/publisher"
)

func main() {
	rabbitURL := os.Getenv("RABBIT_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	queueName := os.Getenv("QUEUE_NAME")
	if queueName == "" {
		queueName = "task_jobs"
	}

	port := os.Getenv("TASKS_PORT")
	if port == "" {
		port = "8082"
	}

	conn := amqpclient.MustConnect(rabbitURL)
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("rabbit channel error: %v", err)
	}
	defer ch.Close()

	jobPublisher := publisher.NewJobPublisher(ch, queueName)

	if err := jobPublisher.EnsureQueue(); err != nil {
		log.Fatalf("queue declare error: %v", err)
	}

	handler := httpapi.NewHandler(jobPublisher)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/jobs/process-task", handler.ProcessTaskJob)

	addr := ":" + port

	log.Println("tasks service started on", addr)
	log.Println("rabbit url:", rabbitURL)
	log.Println("queue name:", queueName)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
