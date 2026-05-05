package cmd

import (
	"fmt"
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
		queue, err := chl.QueueDeclare("hello", false, false, false, false, nil)
		if err != nil {
			panic(err)
		}
		fmt.Println("Success declare a queue", queue)

		// 3. 發送訊息
		body := "Hello World2"
		err = chl.Publish(
			"",
			queue.Name,
			false,
			false,
			amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(body),
			})
		if err != nil {
			panic(err)
		}
		fmt.Println("Success publish a message", body)
	},
}
