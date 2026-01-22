package mess

import (
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"log/slog"
	"time"
)

func useMiddlewares(router *message.Router, logger watermill.LoggerAdapter) {
	router.AddMiddleware(
		middleware.Recoverer,
		SetCorrelationID,
		LogMessageMetadata,
		HandleErrors,
		middleware.Retry{
			MaxRetries:      10,
			InitialInterval: time.Millisecond * 100,
			MaxInterval:     time.Millisecond * 600,
			Multiplier:      2,
			Logger:          logger,
		}.Middleware)
}

func LogMessageMetadata(h message.HandlerFunc) message.HandlerFunc {
	return func(message *message.Message) ([]*message.Message, error) {
		log.FromContext(message.Context()).Info("Handling a message", slog.String("message_id", message.UUID))
		return h(message)
	}
}

func SetCorrelationID(h message.HandlerFunc) message.HandlerFunc {
	return func(message *message.Message) ([]*message.Message, error) {
		mCorrelationID := message.Metadata.Get("correlation_id")

		slog.Info("Setting correlation ID", slog.String("val", mCorrelationID))

		ctx := log.ContextWithCorrelationID(message.Context(), mCorrelationID)
		ctx = log.ToContext(ctx, slog.With("correlation_id", mCorrelationID))

		message.SetContext(ctx)
		return h(message)
	}
}

func HandleErrors(h message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		messages, err := h(msg)
		if err != nil {
			log.FromContext(msg.Context()).Error("Error while handling a message",
				slog.Any("error", err),
				slog.String("message_id", msg.UUID),
			)
			return nil, fmt.Errorf("failed to handle message: %w", err)
		}

		return messages, nil
	}
}
