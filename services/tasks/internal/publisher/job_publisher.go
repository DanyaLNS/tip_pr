package publisher

import (
	"context"
	"encoding/json"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type JobPublisher struct {
	channel   *amqp.Channel
	queueName string
}

func NewJobPublisher(channel *amqp.Channel, queueName string) *JobPublisher {
	return &JobPublisher{
		channel:   channel,
		queueName: queueName,
	}
}

func (p *JobPublisher) EnsureQueue() error {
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

func (p *JobPublisher) PublishJob(ctx context.Context, job any) error {
	if err := p.EnsureQueue(); err != nil {
		return err
	}

	body, err := json.Marshal(job)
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
