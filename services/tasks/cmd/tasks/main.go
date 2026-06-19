package main

import (
	"log"
	"net/http"
	"os"

	"tasks/internal/amqpclient"
	"tasks/internal/httpapi"
	"tasks/internal/publisher"
	"tasks/internal/service"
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

	taskPublisher := publisher.NewTaskPublisher(ch, queueName)

	if err := taskPublisher.EnsureQueue(); err != nil {
		log.Fatalf("queue declare error: %v", err)
	}

	taskService := service.NewTaskService()
	handler := httpapi.NewHandler(taskService, taskPublisher)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/tasks", handler.Tasks)

	addr := ":" + port

	log.Println("tasks service started on", addr)
	log.Println("rabbit url:", rabbitURL)
	log.Println("queue name:", queueName)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
