package event

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/google/uuid"
	"log/slog"
	"tickets/entities"
)

func (h *Handler) IssueReceipt(ctx context.Context, request *entities.TicketBookingConfirmedV1) error {
	log.FromContext(ctx).Info("Issuing receipt for ticket",
		slog.String("ticket_id", request.TicketID),
		slog.String("customer_email", request.CustomerEmail),
	)

	issueReceiptRequest := entities.IssueReceiptRequest{
		TicketID: request.TicketID,
		Price:    request.Price,
	}

	resp, err := h.receiptsService.IssueReceipt(ctx, &issueReceiptRequest)
	if err != nil {
		return fmt.Errorf("failed to issue receipt: %w", err)
	}

	err = h.eventBus.Publish(ctx, &entities.TicketReceiptIssuedV1{
		Header:        entities.NewMessageHeaderWithIdempotencyKey(uuid.NewString()),
		TicketID:      issueReceiptRequest.TicketID,
		ReceiptNumber: resp.ReceiptNumber,
		IssuedAt:      resp.IssuedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to publish ticket receipt issued event: %w", err)
	}

	return nil

}
