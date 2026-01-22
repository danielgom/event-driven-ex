package outbox

import (
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/ThreeDotsLabs/watermill/message"
)

const outboxTopic = "events_to_forward"

func AddForwarderHandler(
	postgresSubscriber message.Subscriber,
	publisher message.Publisher,
	router *message.Router,
	logger watermill.LoggerAdapter,
) {

	_, err := forwarder.NewForwarder(postgresSubscriber, publisher, logger,
		forwarder.Config{
			ForwarderTopic: outboxTopic,
			Middlewares: []message.HandlerMiddleware{
				func(h message.HandlerFunc) message.HandlerFunc {
					return func(msg *message.Message) ([]*message.Message, error) {
						log.FromContext(msg.Context()).With(
							"message_id", msg.UUID,
							"payload", string(msg.Payload),
							"metadata", msg.Metadata,
						).Info("Forwarding message")

						return h(msg)
					}
				},
			},
			Router: router,
		})
	if err != nil {
		panic(err)
	}
}
