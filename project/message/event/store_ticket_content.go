package event

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"log/slog"
	"tickets/entities"
)

func (h *Handler) StoreTicketContent(ctx context.Context, event *entities.TicketBookingConfirmedV1) error {
	log.FromContext(ctx).Info("Storing ticket content",
		slog.String("ticket_id", event.TicketID),
		slog.String("customer_email", event.CustomerEmail),
	)

	name := event.TicketID + "-ticket.html"

	eventB, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal ticket booking confirmed: %w", err)
	}

	err = h.fileApi.UploadFile(ctx, name, string(eventB))
	if err != nil {
		return fmt.Errorf("failed to store ticket content: %w", err)
	}

	tPrint := entities.TicketPrintedV1{
		Header:   entities.NewMessageHeader(),
		TicketID: event.TicketID,
		FileName: name,
	}

	err = h.eventBus.Publish(ctx, tPrint)
	if err != nil {
		return fmt.Errorf("failed to publish ticket printed event: %w", err)
	}

	return nil

}
