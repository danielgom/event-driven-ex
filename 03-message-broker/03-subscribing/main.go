package main

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/redis/go-redis/v9"
	"log"
	"os"
)

func main() {
	logger := watermill.NewSlogLogger(nil)

	redisClient := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	subscriber, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client: redisClient,
	}, logger)
	if err != nil {
		log.Fatal("failed to create redis subscriber: ", err)
	}

	subscribe, err := subscriber.Subscribe(context.Background(), "progress")
	if err != nil {
		log.Fatal("failed to subscribe to progress channel: ", err)
	}

	for msg := range subscribe {
		log.Println(fmt.Sprintf("Message ID: %s - %s", msg.UUID, msg.Payload))
		msg.Ack()
	}

	err = subscriber.Close()
	if err != nil {
		log.Fatal("failed to close subscriber: ", err)
	}
}
