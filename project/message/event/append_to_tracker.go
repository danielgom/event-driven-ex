package event

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"log/slog"
	"tickets/entities"
)

func (h *Handler) AppendToTracker(ctx context.Context, request *entities.TicketBookingConfirmedV1) error {
	log.FromContext(ctx).Info("Appending ticket booking confirmed to tracker",
		slog.String("ticket_id", request.TicketID),
		slog.String("customer_email", request.CustomerEmail),
	)

	err := h.spreadsheetsAPI.AppendRow(ctx, "tickets-to-print",
		[]string{request.TicketID, request.CustomerEmail, request.Price.Amount, request.Price.Currency})
	if err != nil {
		return fmt.Errorf("failed to append to tracker: %w", err)
	}

	slog.Info("Ticket appended to tracker")
	return nil
}
