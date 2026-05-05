package cmd

import (
	"fmt"
	"os"
	"rabbitmq-lab/rabbitmq"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(consumerCmd)
}

var consumerCmd = &cobra.Command{
	Use:   "consumer",
	Short: "接收訊息",
	Run: func(cmd *cobra.Command, args []string) {
		conn, err := rabbitmq.NewConn()
		if err != nil {
			panic(err)
		}
		defer conn.Close()

		fmt.Println("Success connect to RabbitMQ")

		// 1. 建立一個 Channel
		ch1, err := conn.Channel()
		if err != nil {
			panic(err)
		}
		defer ch1.Close()

		fmt.Println("Success open a channel")

		// 2. 確保 Queue 存在
		queue, err := ch1.QueueDeclare("hello", false, false, false, false, nil)
		if err != nil {
			panic(err)
		}
		fmt.Println("Success declare a queue", queue)

		termChan := make(chan os.Signal, 1)
		for {
			select {
			case <-time.After(1 * time.Second):
				msgs, err := ch1.Consume(queue.Name, "", false, false, false, false, nil)
				if err != nil {
					panic(err)
				}
				for msg := range msgs {
					fmt.Printf("Received a message: %s\n", msg.Body)
					err = ch1.Ack(msg.DeliveryTag, false)
					if err != nil {
						panic(err)
					}
				}
			case <-termChan:
				fmt.Println("Connection closed")
				return
			}
		}
	},
}
