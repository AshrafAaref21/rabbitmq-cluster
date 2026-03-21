package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"stream_queue/internal/rabbitmq"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt64OrDefault(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func main() {
	amqpURL := envOrDefault("AMQP_URL", "amqp://guest:guest@localhost:5672/")
	exchange := envOrDefault("STREAM_EXCHANGE", "events.stream")
	queue := envOrDefault("STREAM_QUEUE", "events.stream.q")
	routingKey := envOrDefault("STREAM_ROUTING_KEY", "events")
	maxLengthBytes := envInt64OrDefault("STREAM_MAX_LENGTH_BYTES", 2_000_000_000)
	segmentSizeBytes := envInt64OrDefault("STREAM_SEGMENT_SIZE_BYTES", 500_000_000)
	maxAge := envOrDefault("STREAM_MAX_AGE", "")
	message := envOrDefault("MESSAGE", `{"event":"order.created","id":"123"}`)

	client, err := rabbitmq.NewStreamClient(amqpURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer client.Close()

	if err := client.DeclareDirectExchange(exchange); err != nil {
		log.Fatalf("declare exchange: %v", err)
	}
	if err := client.DeclareStreamQueue(queue, maxLengthBytes, segmentSizeBytes, maxAge); err != nil {
		log.Fatalf("declare stream queue: %v", err)
	}
	if err := client.BindQueue(queue, routingKey, exchange); err != nil {
		log.Fatalf("bind queue: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Publish(ctx, exchange, routingKey, []byte(message)); err != nil {
		log.Fatalf("publish message: %v", err)
	}

	fmt.Printf("stream queue=%s ready (max_length_bytes=%d segment_size_bytes=%d max_age=%q)\n", queue, maxLengthBytes, segmentSizeBytes, maxAge)
	fmt.Printf("published message: %s\n", message)
}
