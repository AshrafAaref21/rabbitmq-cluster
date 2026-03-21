# Go Consumer

Basic standalone RabbitMQ consumer module.

This consumer does not declare exchanges, queues, or bindings.
It only consumes from an existing queue.

## Structure

- cmd/consumer/main.go: app entrypoint
- internal/rabbitmq/consumer.go: RabbitMQ consume logic
- go.mod: module dependencies

## Run

1. Start RabbitMQ cluster from repository root.
2. Run producer once to create topology and publish a message.
3. Run consumer.

```bash
cd consumer
go mod tidy
go run ./cmd/consumer
```

## Environment Variables

- AMQP_URL (default: amqp://guest:guest@localhost:5672/)
- RABBITMQ_QUEUE (default: orders.created)
- CONSUMER_WORKERS (default: 4)
