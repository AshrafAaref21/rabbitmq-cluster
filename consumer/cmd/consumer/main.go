package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"

	"consumer/internal/rabbitmq"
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
	queue := envOrDefault("RABBITMQ_QUEUE", "orders.created")
	workers := envIntOrDefault("CONSUMER_WORKERS", 4)

	consumer, err := rabbitmq.NewConsumer(amqpURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}

	if err := consumer.SetPrefetch(workers); err != nil {
		consumer.Close()
		log.Fatalf("set prefetch: %v", err)
	}

	msgs, err := consumer.Consume(queue)
	if err != nil {
		consumer.Close()
		log.Fatalf("start consume: %v", err)
	}

	fmt.Printf("consuming queue=%s with %d workers\n", queue, workers)
	fmt.Println("press Ctrl+C to stop")

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup
	for i := 1; i <= workers; i++ {
		workerID := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for msg := range msgs {
				fmt.Printf("worker=%d received message: %s\n", workerID, msg.Body)
				if err := msg.Ack(false); err != nil {
					log.Printf("worker=%d ack failed: %v", workerID, err)
				}
			}
		}()
	}

	<-sigs
	fmt.Println("shutting down consumer")
	consumer.Close()
	wg.Wait()
}
