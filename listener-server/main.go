package main

import (
	"fmt"
	"listener/event"
	"log"
	"math"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	// connect to rabbit
	rabbitConection, err := connect()
	if err != nil {
		log.Println("RabbitMQ connection error: ", err)
		os.Exit(1)
	}
	defer rabbitConection.Close()

	// listener to messages
	log.Println("Listening for and consuming RabbitMQ messages.")

	// create consumer
	consumer, err := event.NewConsumer(rabbitConection)
	if err != nil {
		panic(err)
	}

	// watch the queue and consume events
	err = consumer.Listen([]string{"log.INFO", "log.WARNING", "log.ERROR"})
	if err != nil {
		log.Println(err)
	}

}

func connect() (*amqp.Connection, error) {
	var counts int64
	var backoff = 1 * time.Second
	var connection *amqp.Connection

	for {
		c, err := amqp.Dial("amqp://guest:guest@rabbitmq")
		if err != nil {
			fmt.Println("Failed to connect to RabbitMQ", err)
			counts++
		} else {
			connection = c
			log.Println("Connected to RabbitMQ")
			break
		}

		if counts > 5 {
			fmt.Println("Too many connection attempts. Exiting...")
			return nil, err
		}

		backoff = time.Duration(math.Pow(float64(counts), 2)) * time.Second
		fmt.Println("Backing off for", backoff)
		time.Sleep(backoff)
		continue
	}

	return connection, nil
}
