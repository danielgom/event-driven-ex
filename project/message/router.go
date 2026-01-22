package mess

import (
	"fmt"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"strings"
	"tickets/entities"
	"tickets/message/command"
	"tickets/message/event"
	"tickets/read_model"
)

func NewMessageHandlerRouter(
	eventHandler *event.Handler,
	commandHandler *command.Handler,
	rdb *redis.Client,
	opsReadModel *read_model.OpsBookingReadModel,
	logger watermill.LoggerAdapter,
) *message.Router {
	router := message.NewDefaultRouter(logger)

	useMiddlewares(router, logger)

	eventProcessor := event.NewEventProcessor(router, rdb, logger)

	commandProcessor := command.NewCommandProcessor(router, rdb, logger)

	subscriber := NewRedisSubscriber(rdb, logger)

	redisPublisher := NewRedisPublisher(rdb, logger)

	eventProcessorConfig := cqrs.EventProcessorConfig{
		GenerateSubscribeTopic: func(params cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
			return "events", nil
		},
		Marshaler: cqrs.JSONMarshaler{
			GenerateName: cqrs.StructName,
		},
		Logger: logger,
	}

	router.AddNoPublisherHandler("events_splitter",
		"events",
		subscriber,
		func(msg *message.Message) error {
			eventName := eventProcessorConfig.Marshaler.NameFromMessage(msg)
			if eventName == "" {
				return fmt.Errorf("cannot get event name from message")
			}

			eventNameWithVersion := fmt.Sprintf("%s_%s", eventName[:len(eventName)-2], strings.ToLower(eventName[len(eventName)-2:]))

			return redisPublisher.Publish("events."+eventNameWithVersion, msg)
		},
	)

	redisSubscriberDataLake, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client:        rdb,
		ConsumerGroup: "svc-ticket-event-data-lake",
	}, logger)
	if err != nil {
		panic(err)
	}

	eventProcc := cqrs.EventProcessorConfig{
		GenerateSubscribeTopic: func(params cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
			return "events", nil
		},
		Marshaler: cqrs.JSONMarshaler{
			GenerateName: cqrs.StructName,
		},
		Logger: logger,
	}

	router.AddNoPublisherHandler("event_data_lake",
		"events",
		redisSubscriberDataLake,
		func(msg *message.Message) error {
			var ev entities.RawEvent

			err := eventProcessorConfig.Marshaler.Unmarshal(msg, &ev)
			if err != nil {
				return fmt.Errorf("cannot unmarshal event: %w", err)
			}

			eventName := eventProcc.Marshaler.NameFromMessage(msg)
			if eventName == "" {
				return fmt.Errorf("cannot get raw event name from message")
			}

			ev.EventID = uuid.New()
			ev.Name = eventName
			ev.Payload = msg.Payload

			err = eventHandler.RawEventRepository.StoreEvent(msg.Context(), &ev)
			if err != nil {
				return fmt.Errorf("cannot store raw event: %w", err)
			}

			return nil
		})

	err = eventProcessor.AddHandlers(
		cqrs.NewEventHandler("IssueReceiptHandler", eventHandler.IssueReceipt),
		cqrs.NewEventHandler("AppendToTrackerHandler", eventHandler.AppendToTracker),
		cqrs.NewEventHandler("SaveIntoDBHandler", eventHandler.SaveTicket),
		cqrs.NewEventHandler("CancelTicketHandler", eventHandler.CancelTicket),
		cqrs.NewEventHandler("DeleteTicketHandler", eventHandler.DeleteTicket),
		cqrs.NewEventHandler("StoreTicketHandler", eventHandler.StoreTicketContent),
		cqrs.NewEventHandler("AddBookingToDeadNationHandler", eventHandler.AddBookingToDeadNation),
	)
	if err != nil {
		panic(err)
	}

	err = eventProcessor.AddHandlers(
		cqrs.NewEventHandler("Ops.OnBookingMade", opsReadModel.OnBookingMade),
		cqrs.NewEventHandler("Ops.OnTicketReceiptIssued", opsReadModel.OnTicketReceiptIssued),
		cqrs.NewEventHandler("Ops.OnBookingConfirmed", opsReadModel.OnTicketBookingConfirmed),
		cqrs.NewEventHandler("Ops.OnTicketPrinted", opsReadModel.OnTicketPrinted),
		cqrs.NewEventHandler("Ops.OnTicketRefunded", opsReadModel.OnTicketRefunded),
	)
	if err != nil {
		panic(err)
	}

	err = commandProcessor.AddHandlers(
		cqrs.NewCommandHandler("RefundTicketHandler", commandHandler.RefundTicket),
	)
	if err != nil {
		panic(err)
	}

	return router
}
