package command

import (
	"context"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"tickets/entities"
)

type Handler struct {
	eventBus        *cqrs.EventBus
	receiptsService ReceiptsService
	paymentsService PaymentsService
}

func NewCommandHandler(eventBus *cqrs.EventBus, receiptsService ReceiptsService, paymentsService PaymentsService) *Handler {
	if eventBus == nil {
		panic("NewCommandHandler: eventBus is nil")
	}

	if receiptsService == nil {
		panic("NewCommandHandler: receiptsClient is nil")
	}

	if paymentsService == nil {
		panic("NewCommandHandler: paymentsClient is nil")
	}

	return &Handler{eventBus: eventBus, receiptsService: receiptsService, paymentsService: paymentsService}
}

type ReceiptsService interface {
	RefundReceipt(ctx context.Context, command *entities.VoidReceipt) error
}

type PaymentsService interface {
	RefundPayment(ctx context.Context, refundPayment *entities.PaymentRefund) error
}
