package rabbitsetup

import amqp "github.com/rabbitmq/amqp091-go"

const (
	TaskJobsQueue = "task_jobs"
	TaskJobsDLQ   = "task_jobs_dlq"
)

func DeclareQueues(ch *amqp.Channel) error {
	_, err := ch.QueueDeclare(
		TaskJobsDLQ,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	args := amqp.Table{
		"x-dead-letter-routing-key": TaskJobsDLQ,
	}

	_, err = ch.QueueDeclare(
		TaskJobsQueue,
		true,
		false,
		false,
		false,
		args,
	)

	return err
}
