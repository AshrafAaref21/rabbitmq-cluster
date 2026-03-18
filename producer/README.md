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
- `RABBITMQ_ROUTING_KEY` (default: `created`)
- `MESSAGE` (default: sample JSON)
