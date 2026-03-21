package rabbitmq

import amqp "github.com/rabbitmq/amqp091-go"

type Consumer struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewConsumer(amqpURL string) (*Consumer, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &Consumer{conn: conn, ch: ch}, nil
}

func (c *Consumer) DeclareDirectExchange(name string) error {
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

func (c *Consumer) DeclareQueue(name string) error {
	_, err := c.ch.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
	return err
}

func (c *Consumer) BindQueue(queue, routingKey, exchange string) error {
	return c.ch.QueueBind(
		queue,
		routingKey,
		exchange,
		false,
		nil,
	)
}

func (c *Consumer) Consume(queue string) (<-chan amqp.Delivery, error) {
	return c.ch.Consume(
		queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
}

func (c *Consumer) SetPrefetch(count int) error {
	return c.ch.Qos(
		count,
		0,
		false,
	)
}

func (c *Consumer) Close() {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
