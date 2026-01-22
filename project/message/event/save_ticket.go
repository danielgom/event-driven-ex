package event

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"log/slog"
	"tickets/entities"
)

func (h *Handler) SaveTicket(ctx context.Context, event *entities.TicketBookingConfirmedV1) error {
	log.FromContext(ctx).Info("Saving ticket into DB",
		slog.String("ticket_id", event.TicketID),
		slog.String("customer_email", event.CustomerEmail))

	err := h.ticketRepository.StoreTicket(ctx, &entities.Ticket{
		TicketID:      event.TicketID,
		CustomerEmail: event.CustomerEmail,
		Price:         event.Price,
	})
	if err != nil {
		return fmt.Errorf("failed to save ticket: %w", err)
	}

	return nil
}
