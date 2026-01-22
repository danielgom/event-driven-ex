package command

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/google/uuid"
	"tickets/entities"
)

var errMissingIdempotencyKey = fmt.Errorf("missing idempotency key")

func (h Handler) RefundTicket(ctx context.Context, rTicket *entities.RefundTicketV1) error {
	log.FromContext(ctx).Info("Sending refund ticket command to void receipt")

	if rTicket.Header.IdempotencyKey == "" {
		return errMissingIdempotencyKey
	}

	err := h.receiptsService.RefundReceipt(ctx, &entities.VoidReceipt{
		TicketID:       rTicket.TicketID,
		Reason:         "ticket refunded",
		IdempotencyKey: rTicket.Header.IdempotencyKey,
	})
	if err != nil {
		return fmt.Errorf("failed to refund ticket: %w", err)
	}

	err = h.paymentsService.RefundPayment(ctx, &entities.PaymentRefund{
		TicketID:       rTicket.TicketID,
		RefundReason:   "ticket refunded",
		IdempotencyKey: rTicket.Header.IdempotencyKey,
	})
	if err != nil {
		return fmt.Errorf("failed to refund payment: %w", err)
	}

	err = h.eventBus.Publish(ctx, &entities.TicketRefundedV1{
		Header:   entities.NewMessageHeaderWithIdempotencyKey(uuid.NewString()),
		TicketID: rTicket.TicketID,
	})
	if err != nil {
		return fmt.Errorf("failed to publish ticket refunded event: %w", err)
	}

	return nil
}
