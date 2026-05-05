package rabbitmq

import "github.com/streadway/amqp"

// NewConn 建立與 RabbitMQ 的連線
func NewConn() (*amqp.Connection, error) {
	return amqp.Dial("amqp://root:root@localhost:5672/")
}
