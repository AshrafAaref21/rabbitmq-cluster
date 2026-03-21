# Go Producer (Basic Structure)

## Structure

- `cmd/producer/main.go`: app entrypoint
- `internal/rabbitmq/publisher.go`: RabbitMQ publish logic
- `go.mod`: module dependencies

## Run

```bash
cd producer
go mod tidy
go run ./cmd/producer
```

## Env Vars

- `AMQP_URL` (default: `amqp://guest:guest@localhost:5672/`)
- `RABBITMQ_EXCHANGE` (default: `orders`)
- `RABBITMQ_EXCHANGE_TYPE` (default: `direct`; options: `direct`, `topic`, `fanout`, `headers`)
- `RABBITMQ_QUEUE` (default: `orders.created`)
- `RABBITMQ_QUEUE_TYPE` (default: `classic`; options: `classic`, `quorum`, `stream`)
- `RABBITMQ_ROUTING_KEY` (default: `created`)
- `RABBITMQ_BIND_HEADERS` (used for `headers` exchange, default: `x-match=all,event=order.created`)
- `RABBITMQ_PUBLISH_HEADERS` (used for `headers` exchange, default: `event=order.created`)
- `MESSAGE` (default: sample JSON)
