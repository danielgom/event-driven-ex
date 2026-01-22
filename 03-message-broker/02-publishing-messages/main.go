package main

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
	"log"
	"log/slog"
	"os"
)

func main() {
	logger := watermill.NewSlogLogger(slog.Default())

	redisClient := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	publisher, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client: redisClient,
	}, logger)
	if err != nil {
		log.Fatal("failed to create redis publisher: ", err)
	}

	err = publisher.Publish("progress",
		&message.Message{
			UUID:    watermill.NewUUID(),
			Payload: []byte("50"),
		},
		&message.Message{
			UUID:    watermill.NewUUID(),
			Payload: []byte("100"),
		})
	if err != nil {
		log.Fatal("failed to publish messages: ", err)
	}
}
