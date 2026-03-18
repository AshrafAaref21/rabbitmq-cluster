package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"producer/internal/rabbitmq"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	amqpURL := envOrDefault("AMQP_URL", "amqp://guest:guest@localhost:5672/")
	exchange := envOrDefault("RABBITMQ_EXCHANGE", "orders")
	queue := envOrDefault("RABBITMQ_QUEUE", "orders.created")
	routingKey := envOrDefault("RABBITMQ_ROUTING_KEY", "created")
	message := envOrDefault("MESSAGE", `{"event":"order.created","id":"123"}`)

	publisher, err := rabbitmq.NewPublisher(amqpURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer publisher.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := publisher.DeclareDirectExchange(exchange); err != nil {
		log.Fatalf("declare exchange: %v", err)
	}

	if err := publisher.DeclareQueue(queue); err != nil {
		log.Fatalf("declare queue: %v", err)
	}

	if err := publisher.BindQueue(queue, routingKey, exchange); err != nil {
		log.Fatalf("bind queue: %v", err)
	}

	if err := publisher.Publish(ctx, exchange, routingKey, []byte(message)); err != nil {
		log.Fatalf("publish message: %v", err)
	}

	fmt.Printf("queue=%s bound to exchange=%s with routing_key=%s\n", queue, exchange, routingKey)
	fmt.Printf("published message: %s\n", message)
}
