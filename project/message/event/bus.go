package event

import (
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"tickets/entities"
)

func NewEventBus(pub message.Publisher) *cqrs.EventBus {
	eventBus, err := cqrs.NewEventBusWithConfig(
		log.CorrelationPublisherDecorator{Publisher: pub},
		cqrs.EventBusConfig{
			GeneratePublishTopic: func(params cqrs.GenerateEventPublishTopicParams) (string, error) {
				event, ok := params.Event.(entities.Event)
				if !ok {
					return "", fmt.Errorf("event is not of type entities.Event %s", params.EventName)
				}

				if event.IsInternal() {
					return "internal-events.svc-tickets." + params.EventName, nil
				}

				return "events", nil
			},
			Marshaler: cqrs.JSONMarshaler{
				GenerateName: cqrs.StructName,
			},
			Logger: nil,
		})
	if err != nil {
		panic(err)
	}

	return eventBus
}
