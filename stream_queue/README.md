# RabbitMQ Stream Queue (Go)

Minimal stream producer/consumer using AMQP 0.9.1 client and RabbitMQ stream queue arguments.

## Important Stream Queue Settings

The producer declares the stream queue with:

- `x-queue-type=stream`
- `x-max-length-bytes`
- `x-stream-max-segment-size-bytes`
- optional `x-max-age`

## Producer

```bash
cd stream_queue
go mod tidy
go run ./cmd/producer
```

Optional env vars:

- `AMQP_URL` (default: `amqp://guest:guest@localhost:5672/`)
- `STREAM_EXCHANGE` (default: `events.stream`)
- `STREAM_QUEUE` (default: `events.stream.q`)
- `STREAM_ROUTING_KEY` (default: `events`)
- `STREAM_MAX_LENGTH_BYTES` (default: `2000000000`)
- `STREAM_SEGMENT_SIZE_BYTES` (default: `500000000`)
- `STREAM_MAX_AGE` (example: `7D`, `12h`, default empty)
- `MESSAGE` (default sample JSON)

## Consumer

```bash
cd stream_queue
go run ./cmd/consumer
```

Optional env vars:

- `AMQP_URL` (default: `amqp://guest:guest@localhost:5672/`)
- `STREAM_QUEUE` (default: `events.stream.q`)
- `STREAM_OFFSET` (default: `next`; common values: `first`, `last`, `next`)
- `CONSUMER_PREFETCH` (default: `100`)

## Notes

- Producer is responsible for stream queue declaration/topology.
- Consumer only consumes from existing stream queue.
- If queue already exists with different arguments, RabbitMQ will reject redeclaration.
