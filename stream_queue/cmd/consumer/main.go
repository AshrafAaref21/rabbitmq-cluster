package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"stream_queue/internal/rabbitmq"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func main() {
	amqpURL := envOrDefault("AMQP_URL", "amqp://guest:guest@localhost:5672/")
	queue := envOrDefault("STREAM_QUEUE", "events.stream.q")
	offset := envOrDefault("STREAM_OFFSET", "next")
	prefetch := envIntOrDefault("CONSUMER_PREFETCH", 100)

	client, err := rabbitmq.NewStreamClient(amqpURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer client.Close()

	if err := client.SetPrefetch(prefetch); err != nil {
		log.Fatalf("set prefetch: %v", err)
	}

	msgs, err := client.Consume(queue, "", offset)
	if err != nil {
		log.Fatalf("start consume: %v", err)
	}

	fmt.Printf("consuming stream queue=%s offset=%s prefetch=%d\n", queue, offset, prefetch)
	fmt.Println("press Ctrl+C to stop")

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for msg := range msgs {
			fmt.Printf("stream message: %s\n", msg.Body)
			if err := msg.Ack(false); err != nil {
				log.Printf("ack failed: %v", err)
			}
		}
	}()

	<-sigs
	fmt.Println("shutting down stream consumer")
}
