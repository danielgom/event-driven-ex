package event

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"log/slog"
	"tickets/entities"
)

func (h *Handler) CancelTicket(ctx context.Context, request *entities.TicketBookingCanceledV1) error {
	log.FromContext(ctx).Info("Appending ticket canceled to refund sheet",
		slog.String("ticket_id", request.TicketID),
		slog.String("customer_email", request.CustomerEmail),
	)

	err := h.spreadsheetsAPI.AppendRow(ctx, "tickets-to-refund",
		[]string{request.TicketID, request.CustomerEmail, request.Price.Amount, request.Price.Currency})
	if err != nil {
		return fmt.Errorf("failed to append to refund sheet: %w", err)
	}

	slog.Info("Ticket appended to refund sheet")
	return nil
}
