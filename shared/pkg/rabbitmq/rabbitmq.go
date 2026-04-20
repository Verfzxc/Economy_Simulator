package rabbitmq

import (
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Connect opens an AMQP connection and channel with retry logic.
func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			ch, err := conn.Channel()
			if err != nil {
				conn.Close()
				return nil, nil, fmt.Errorf("rabbitmq channel: %w", err)
			}
			return conn, ch, nil
		}
		log.Printf("RabbitMQ not ready, retry %d...", i+1)
		time.Sleep(2 * time.Second)
	}

	return nil, nil, fmt.Errorf("rabbitmq dial timeout: %w", err)
}

// DeclareQueue ensures a durable queue exists.
func DeclareQueue(ch *amqp.Channel, name string) (amqp.Queue, error) {
	return ch.QueueDeclare(
		name,  // name
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // args
	)
}

// Publish sends a message to the given queue.
func Publish(ch *amqp.Channel, queue string, body []byte) error {
	return ch.Publish(
		"",    // exchange
		queue, // routing key
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
