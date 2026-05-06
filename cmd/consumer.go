package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"rabbitmq-lab/rabbitmq"
	"strings"
	"syscall"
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

		chl, err := conn.Channel()
		if err != nil {
			panic(err)
		}
		defer chl.Close()

		fmt.Println("Success open a channel")

		// 1. 確保 Queue 存在 (durable: true)
		queue, err := chl.QueueDeclare("hello", true, false, false, false, nil)
		if err != nil {
			panic(err)
		}
		fmt.Println("Success declare a queue", queue)

		// 2. 設定 QoS (Prefetch count = 1)
		// 這保證了 RabbitMQ 在同一時間只會發送一條訊息給同一個 Consumer
		err = chl.Qos(1, 0, false)
		if err != nil {
			panic(err)
		}

		// 3. 開始消費 (autoAck: false)
		msgs, err := chl.Consume(queue.Name, "", false, false, false, false, nil)
		if err != nil {
			panic(err)
		}

		// 設定信號監聽用於優雅關閉
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		fmt.Println(" [*] Waiting for messages. To exit press CTRL+C")

		// 4. 處理訊息
		go func() {
			for msg := range msgs {
				fmt.Printf("Received a message: %s\n", msg.Body)

				// 模擬耗時任務：計算點的數量
				dotCount := strings.Count(string(msg.Body), ".")
				for i := 0; i < dotCount; i++ {
					time.Sleep(1 * time.Second)
					fmt.Print(".")
				}
				fmt.Printf("\n [x] Work done\n")

				// 手動發送 Ack
				err = msg.Ack(false)
				if err != nil {
					fmt.Printf("Error acknowledging message: %s\n", err)
				}
			}
		}()

		// 阻塞直到收到退出信號
		<-sigChan
		fmt.Println("\nConsumer shutting down...")
	},
}
