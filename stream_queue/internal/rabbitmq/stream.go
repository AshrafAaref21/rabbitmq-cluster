package rabbitmq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type StreamClient struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewStreamClient(amqpURL string) (*StreamClient, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &StreamClient{conn: conn, ch: ch}, nil
}

func (c *StreamClient) DeclareDirectExchange(name string) error {
	return c.ch.ExchangeDeclare(
		name,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
}

func (c *StreamClient) DeclareStreamQueue(name string, maxLengthBytes int64, segmentSizeBytes int64, maxAge string) error {
	args := amqp.Table{
		"x-queue-type":                    "stream",
		"x-max-length-bytes":              maxLengthBytes,
		"x-stream-max-segment-size-bytes": segmentSizeBytes,
	}
	if maxAge != "" {
		args["x-max-age"] = maxAge
	}

	_, err := c.ch.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		args,
	)
	return err
}

func (c *StreamClient) BindQueue(queue, routingKey, exchange string) error {
	return c.ch.QueueBind(queue, routingKey, exchange, false, nil)
}

func (c *StreamClient) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	return c.ch.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
}

func (c *StreamClient) SetPrefetch(count int) error {
	return c.ch.Qos(count, 0, false)
}

func (c *StreamClient) Consume(queue, consumerTag, offset string) (<-chan amqp.Delivery, error) {
	args := amqp.Table{}
	if offset != "" {
		args["x-stream-offset"] = offset
	}
	return c.ch.Consume(
		queue,
		consumerTag,
		false,
		false,
		false,
		false,
		args,
	)
}

func (c *StreamClient) Close() {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
