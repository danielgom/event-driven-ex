package event

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"log/slog"
	"tickets/entities"
)

func (h *Handler) DeleteTicket(ctx context.Context, request *entities.TicketBookingCanceledV1) error {
	log.FromContext(ctx).Info("Deleting ticket",
		slog.String("ticket_id", request.TicketID),
		slog.String("customer_email", request.CustomerEmail),
	)

	err := h.ticketRepository.DeleteTicket(ctx, request.TicketID)
	if err != nil {
		return fmt.Errorf("failed to delete ticket: %w", err)
	}

	return nil
}
