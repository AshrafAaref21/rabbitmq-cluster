package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"consumer/internal/rabbitmq"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	amqpURL := envOrDefault("AMQP_URL", "amqp://guest:guest@localhost:5672/")
	queue := envOrDefault("RABBITMQ_QUEUE", "orders.created")

	consumer, err := rabbitmq.NewConsumer(amqpURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer consumer.Close()

	msgs, err := consumer.Consume(queue)
	if err != nil {
		log.Fatalf("start consume: %v", err)
	}

	fmt.Printf("consuming queue=%s\n", queue)
	fmt.Println("press Ctrl+C to stop")

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for msg := range msgs {
			fmt.Printf("received message: %s\n", msg.Body)
			if err := msg.Ack(false); err != nil {
				log.Printf("ack failed: %v", err)
			}
		}
	}()

	<-sigs
	fmt.Println("shutting down consumer")
}
