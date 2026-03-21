package rabbitmq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

// ExchangeType represents the RabbitMQ exchange type.
// Valid values: direct, topic, fanout, headers
type ExchangeType string

const (
	ExchangeTypeDirect  ExchangeType = "direct"
	ExchangeTypeTopic   ExchangeType = "topic"
	ExchangeTypeFanout  ExchangeType = "fanout"
	ExchangeTypeHeaders ExchangeType = "headers"
)

func NewPublisher(amqpURL string) (*Publisher, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &Publisher{conn: conn, ch: ch}, nil
}

func (p *Publisher) DeclareExchange(name string, exchangeType ExchangeType) error {
	t := string(exchangeType)
	if t == "" {
		t = string(ExchangeTypeDirect)
	}

	return p.ch.ExchangeDeclare(
		name,
		t,
		true,
		false,
		false,
		false,
		nil,
	)
}

func (p *Publisher) DeclareDirectExchange(name string) error {
	return p.DeclareExchange(name, ExchangeTypeDirect)
}

// QueueType represents the RabbitMQ queue type.
// Valid values: classic, quorum, stream
type QueueType string

const (
	QueueTypeClassic QueueType = "classic"
	QueueTypeQuorum  QueueType = "quorum"
	QueueTypeStream  QueueType = "stream"
)

func (p *Publisher) DeclareQueue(name string, queueType QueueType) error {
	var args amqp.Table
	if queueType != "" {
		args = amqp.Table{"x-queue-type": string(queueType)}
	}
	_, err := p.ch.QueueDeclare(
		name,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		args,  // arguments
	)
	return err
}

func (p *Publisher) BindQueue(queue, routingKey, exchange string) error {
	return p.BindQueueWithArgs(queue, routingKey, exchange, nil)
}

func (p *Publisher) BindQueueWithArgs(queue, routingKey, exchange string, args amqp.Table) error {
	return p.ch.QueueBind(
		queue,
		routingKey,
		exchange,
		false,
		args,
	)
}

func (p *Publisher) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	return p.PublishWithHeaders(ctx, exchange, routingKey, body, nil)
}

func (p *Publisher) PublishWithHeaders(ctx context.Context, exchange, routingKey string, body []byte, headers amqp.Table) error {
	return p.ch.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Headers:     headers,
			Body:        body,
		},
	)
}

func (p *Publisher) Close() {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		_ = p.conn.Close()
	}
}
