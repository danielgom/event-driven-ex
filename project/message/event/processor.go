package event

import (
	"fmt"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
	"strings"
	"tickets/entities"
)

func NewEventProcessor(router *message.Router, rdb *redis.Client, logger watermill.LoggerAdapter) *cqrs.EventProcessor {
	eventProcessor, err := cqrs.NewEventProcessorWithConfig(
		router,
		cqrs.EventProcessorConfig{
			GenerateSubscribeTopic: func(params cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
				handlerEvent := params.EventHandler.NewEvent()
				event, ok := handlerEvent.(entities.Event)
				if !ok {
					return "", fmt.Errorf("invalid event type: %T doesn't implement entities.Event", handlerEvent)
				}

				eventName := params.EventName
				var topicName string
				if event.IsInternal() {
					topicName = "internal-events.svc-tickets." + eventName
				} else {
					topicName = "events." + fmt.Sprintf("%s_%s", eventName[:len(eventName)-2], strings.ToLower(eventName[len(eventName)-2:]))
				}

				return topicName, nil
			},
			SubscriberConstructor: func(params cqrs.EventProcessorSubscriberConstructorParams) (message.Subscriber, error) {
				return redisstream.NewSubscriber(redisstream.SubscriberConfig{
					Client:        rdb,
					ConsumerGroup: "svc-tickets.events." + params.HandlerName,
				}, logger)
			},
			Marshaler: cqrs.JSONMarshaler{
				GenerateName: cqrs.StructName,
			},
			Logger: logger,
		})
	if err != nil {
		panic(err)
	}

	return eventProcessor
}
