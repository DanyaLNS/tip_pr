cd deploy/rabbit
docker compose up -d
docker compose ps

worker startup 
cd services/worker

export RABBIT_URL="amqp://guest:guest@localhost:5672/"

go run ./cmd/worker

tasks startup 
cd services/tasks

export RABBIT_URL="amqp://guest:guest@localhost:5672/"
export QUEUE_NAME="task_jobs"
export TASKS_PORT="8082"

go run ./cmd/tasks

check success tasks 
curl -i -X POST http://localhost:8082/v1/jobs/process-task \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer demo-token" \
  -d '{"task_id":"t_001"}'

check retry 
curl -i -X POST http://localhost:8082/v1/jobs/process-task \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer demo-token" \
  -d '{"task_id":"t_fail"}'