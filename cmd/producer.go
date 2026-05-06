package cmd

import (
	"fmt"
	"math/rand"
	"rabbitmq-lab/rabbitmq"

	"github.com/spf13/cobra"
	"github.com/streadway/amqp"
)

func init() {
	rootCmd.AddCommand(producerCmd)
}

var producerCmd = &cobra.Command{
	Use:   "producer",
	Short: "發送訊息到 RabbitMQ",
	Run: func(cmd *cobra.Command, args []string) {
		conn, err := rabbitmq.NewConn()
		if err != nil {
			panic(err)
		}
		defer conn.Close()

		fmt.Println("Success connect to RabbitMQ")

		// 1. 建立一個 Channel
		chl, err := conn.Channel()
		if err != nil {
			panic(err)
		}
		defer chl.Close()

		fmt.Println("Success open a channel")

		// 2. 確保 Queue 存在
		queue, err := chl.QueueDeclare("hello", true, false, false, false, nil)
		if err != nil {
			panic(err)
		}
		fmt.Println("Success declare a queue", queue)

		// 3. 發送訊息
		sleepSecond := rand.Intn(10) + 1
		body := "task"
		for i := 0; i < sleepSecond; i++ {
			body += "."
		}
		err = chl.Publish(
			"",
			queue.Name,
			false,
			false,
			amqp.Publishing{
				ContentType:  "text/plain",
				DeliveryMode: amqp.Persistent,
				Body:         []byte(body),
			})
		if err != nil {
			panic(err)
		}
		fmt.Println("Success publish a message", body)
	},
}
