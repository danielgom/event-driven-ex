package adapters

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/payments"
	"net/http"
	"tickets/entities"
)

type PaymentsServiceClient struct {
	clients *clients.Clients
}

func NewPaymentsServiceClient(clients *clients.Clients) PaymentsServiceClient {
	if clients == nil {
		panic("NewPaymentsServiceClient: clients is nil")
	}

	return PaymentsServiceClient{clients: clients}
}

func (c PaymentsServiceClient) RefundPayment(ctx context.Context, refundPayment *entities.PaymentRefund) error {
	resp, err := c.clients.Payments.PutRefundsWithResponse(ctx, payments.PaymentRefundRequest{
		PaymentReference: refundPayment.TicketID,
		Reason:           refundPayment.RefundReason,
		DeduplicationId:  &refundPayment.IdempotencyKey,
	})
	if err != nil {
		return fmt.Errorf("failed to post refund for payment %s: %w", refundPayment.TicketID, err)
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("unexpected for /payments-api/refunds status code: %d", resp.StatusCode())
	}

	return nil
}
