package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"producer/internal/rabbitmq"

	amqp "github.com/rabbitmq/amqp091-go"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseHeaders(value string) amqp.Table {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	headers := amqp.Table{}
	pairs := strings.Split(value, ",")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}

		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}

		headers[key] = val
	}

	if len(headers) == 0 {
		return nil
	}
	return headers
}

func main() {
	amqpURL := envOrDefault("AMQP_URL", "amqp://guest:guest@localhost:5672/")
	exchange := envOrDefault("RABBITMQ_EXCHANGE", "orders")
	exchangeType := rabbitmq.ExchangeType(envOrDefault("RABBITMQ_EXCHANGE_TYPE", string(rabbitmq.ExchangeTypeDirect)))
	queue := envOrDefault("RABBITMQ_QUEUE", "orders.created")
	queueType := rabbitmq.QueueType(envOrDefault("RABBITMQ_QUEUE_TYPE", string(rabbitmq.QueueTypeClassic)))
	routingKey := envOrDefault("RABBITMQ_ROUTING_KEY", "created")
	bindHeaders := parseHeaders(envOrDefault("RABBITMQ_BIND_HEADERS", "x-match=all,event=order.created"))
	publishHeaders := parseHeaders(envOrDefault("RABBITMQ_PUBLISH_HEADERS", "event=order.created"))
	message := envOrDefault("MESSAGE", `{"event":"order.created","id":"123"}`)

	publisher, err := rabbitmq.NewPublisher(amqpURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer publisher.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := publisher.DeclareExchange(exchange, exchangeType); err != nil {
		log.Fatalf("declare exchange: %v", err)
	}

	if err := publisher.DeclareQueue(queue, queueType); err != nil {
		log.Fatalf("declare queue: %v", err)
	}

	bindRoutingKey := routingKey
	publishRoutingKey := routingKey
	var bindArgs amqp.Table
	var msgHeaders amqp.Table
	if exchangeType == rabbitmq.ExchangeTypeHeaders {
		bindRoutingKey = ""
		publishRoutingKey = ""
		bindArgs = bindHeaders
		msgHeaders = publishHeaders
	}

	if err := publisher.BindQueueWithArgs(queue, bindRoutingKey, exchange, bindArgs); err != nil {
		log.Fatalf("bind queue: %v", err)
	}

	if err := publisher.PublishWithHeaders(ctx, exchange, publishRoutingKey, []byte(message), msgHeaders); err != nil {
		log.Fatalf("publish message: %v", err)
	}

	fmt.Printf("queue=%s bound to exchange=%s with routing_key=%s\n", queue, exchange, routingKey)
	fmt.Printf("published message: %s\n", message)
}
