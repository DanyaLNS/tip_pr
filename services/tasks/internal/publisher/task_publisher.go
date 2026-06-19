package publisher

import (
	"context"
	"encoding/json"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"tasks/internal/events"
)

type TaskPublisher struct {
	channel   *amqp.Channel
	queueName string
}

func NewTaskPublisher(channel *amqp.Channel, queueName string) *TaskPublisher {
	return &TaskPublisher{
		channel:   channel,
		queueName: queueName,
	}
}

func (p *TaskPublisher) EnsureQueue() error {
	_, err := p.channel.QueueDeclare(
		p.queueName,
		true,
		false,
		false,
		false,
		nil,
	)

	return err
}

func (p *TaskPublisher) PublishTaskCreated(ctx context.Context, taskID string, requestID string) error {
	if err := p.EnsureQueue(); err != nil {
		return err
	}

	msg := events.TaskEvent{
		Event:     "task.created",
		TaskID:    taskID,
		TS:        time.Now().UTC().Format(time.RFC3339),
		RequestID: requestID,
		Producer:  "tasks-service",
		Version:   "1",
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return p.channel.PublishWithContext(
		ctx,
		"",
		p.queueName,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now().UTC(),
			Body:         body,
		},
	)
}
