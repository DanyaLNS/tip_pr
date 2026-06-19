package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"worker/internal/jobs"
	"worker/internal/publisher"
	"worker/internal/rabbitsetup"
	"worker/internal/store"

	amqp "github.com/rabbitmq/amqp091-go"
)

const maxAttempts = 3

type JobConsumer struct {
	channel   *amqp.Channel
	processed *store.ProcessedStore
}

func NewJobConsumer(channel *amqp.Channel, processed *store.ProcessedStore) *JobConsumer {
	return &JobConsumer{
		channel:   channel,
		processed: processed,
	}
}

func (c *JobConsumer) Consume() error {
	if err := rabbitsetup.DeclareQueues(c.channel); err != nil {
		return err
	}

	if err := c.channel.Qos(1, 0, false); err != nil {
		return err
	}

	msgs, err := c.channel.Consume(
		rabbitsetup.TaskJobsQueue,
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

	log.Println("worker started, waiting for jobs...")

	for d := range msgs {
		c.handleDelivery(d)
	}

	return nil
}

func (c *JobConsumer) handleDelivery(d amqp.Delivery) {
	var job jobs.TaskJob

	if err := json.Unmarshal(d.Body, &job); err != nil {
		log.Printf("bad message: %v body=%s", err, string(d.Body))
		_ = d.Nack(false, false)
		return
	}

	if c.processed.Exists(job.MessageID) {
		log.Printf("duplicate message skipped message_id=%s task_id=%s", job.MessageID, job.TaskID)
		_ = d.Ack(false)
		return
	}

	log.Printf(
		"received job=%s task_id=%s attempt=%d message_id=%s",
		job.Job,
		job.TaskID,
		job.Attempt,
		job.MessageID,
	)

	if err := processTask(job); err != nil {
		log.Printf(
			"processing error task_id=%s attempt=%d message_id=%s error=%v",
			job.TaskID,
			job.Attempt,
			job.MessageID,
			err,
		)

		c.handleRetryOrDLQ(d, job)
		return
	}

	c.processed.MarkDone(job.MessageID)

	if err := d.Ack(false); err != nil {
		log.Printf("ack error: %v", err)
		return
	}

	log.Printf("processed successfully task_id=%s message_id=%s ack=true", job.TaskID, job.MessageID)
}

func (c *JobConsumer) handleRetryOrDLQ(d amqp.Delivery, job jobs.TaskJob) {
	job.Attempt++

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if job.Attempt <= maxAttempts {
		if err := publisher.PublishJob(ctx, c.channel, rabbitsetup.TaskJobsQueue, job); err != nil {
			log.Printf("retry publish error task_id=%s attempt=%d message_id=%s error=%v", job.TaskID, job.Attempt, job.MessageID, err)
			_ = d.Nack(false, true)
			return
		}

		log.Printf("published retry task_id=%s next_attempt=%d message_id=%s", job.TaskID, job.Attempt, job.MessageID)
		_ = d.Ack(false)
		return
	}

	if err := publisher.PublishJob(ctx, c.channel, rabbitsetup.TaskJobsDLQ, job); err != nil {
		log.Printf("dlq publish error task_id=%s attempt=%d message_id=%s error=%v", job.TaskID, job.Attempt, job.MessageID, err)
		_ = d.Nack(false, true)
		return
	}

	log.Printf("sent to DLQ task_id=%s final_attempt=%d message_id=%s", job.TaskID, job.Attempt, job.MessageID)
	_ = d.Ack(false)
}

func processTask(job jobs.TaskJob) error {
	time.Sleep(2 * time.Second)

	if job.TaskID == "t_fail" {
		return fmt.Errorf("simulated processing error")
	}

	return nil
}
