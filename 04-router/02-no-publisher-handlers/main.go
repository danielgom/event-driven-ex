package main

import (
	"context"
	"github.com/ThreeDotsLabs/watermill/message"
	"log"
	"os"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/redis/go-redis/v9"
)

func main() {
	logger := watermill.NewSlogLogger(nil)

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	router := message.NewDefaultRouter(logger)

	sub, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client: rdb,
	}, logger)
	if err != nil {
		panic(err)
	}

	router.AddNoPublisherHandler(
		"no-pub-handler",
		"temperature-fahrenheit",
		sub,
		func(msg *message.Message) error {
			log.Println("Temperature read:", string(msg.Payload))
			return nil
		})

	err = router.Run(context.Background())
	if err != nil {
		panic(err)
	}
}
