package consumer

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"worker/internal/events"
)

type TaskConsumer struct {
	channel   *amqp.Channel
	queueName string
}

func NewTaskConsumer(channel *amqp.Channel, queueName string) *TaskConsumer {
	return &TaskConsumer{
		channel:   channel,
		queueName: queueName,
	}
}

func (c *TaskConsumer) EnsureQueue() error {
	_, err := c.channel.QueueDeclare(
		c.queueName,
		true,
		false,
		false,
		false,
		nil,
	)

	return err
}

func (c *TaskConsumer) Consume() error {
	if err := c.EnsureQueue(); err != nil {
		return err
	}

	if err := c.channel.Qos(1, 0, false); err != nil {
		return err
	}

	msgs, err := c.channel.Consume(
		c.queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Println("worker started, waiting for messages...")

	for d := range msgs {
		var ev events.TaskEvent

		if err := json.Unmarshal(d.Body, &ev); err != nil {
			log.Printf("bad message: %v body=%s", err, string(d.Body))

			if nackErr := d.Nack(false, false); nackErr != nil {
				log.Printf("nack error: %v", nackErr)
			}

			continue
		}

		log.Printf(
			"received event=%s task_id=%s ts=%s request_id=%s producer=%s version=%s",
			ev.Event,
			ev.TaskID,
			ev.TS,
			ev.RequestID,
			ev.Producer,
			ev.Version,
		)

		if err := d.Ack(false); err != nil {
			log.Printf("ack error: %v", err)
		}
	}

	return nil
}
