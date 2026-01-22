package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
)

type PaymentCompleted struct {
	PaymentID   string `json:"payment_id"`
	OrderID     string `json:"order_id"`
	CompletedAt string `json:"completed_at"`
}

type OrderConfirmed struct {
	OrderID     string `json:"order_id"`
	ConfirmedAt string `json:"confirmed_at"`
}

func main() {
	logger := watermill.NewSlogLogger(nil)

	router := message.NewDefaultRouter(logger)

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	sub, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client: rdb,
	}, logger)
	if err != nil {
		panic(err)
	}

	pub, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client: rdb,
	}, logger)
	if err != nil {
		panic(err)
	}

	router.AddHandler(
		"payment-completed-handler",
		"payment-completed",
		sub,
		"order-confirmed",
		pub,
		func(msg *message.Message) ([]*message.Message, error) {
			var paymentCompleted PaymentCompleted
			err = json.Unmarshal(msg.Payload, &paymentCompleted)
			if err != nil {
				return nil, fmt.Errorf("failed to unmarshal payment completed event: %w", err)
			}

			orderConfirmed := OrderConfirmed{
				OrderID:     paymentCompleted.OrderID,
				ConfirmedAt: paymentCompleted.CompletedAt,
			}

			orderConfirmedB, err := json.Marshal(orderConfirmed)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal payment completed event: %w", err)
			}

			orderConfirmedM := message.NewMessage(watermill.NewUUID(), orderConfirmedB)

			return []*message.Message{orderConfirmedM}, nil
		})

	err = router.Run(context.Background())
	if err != nil {
		panic(err)
	}
}
