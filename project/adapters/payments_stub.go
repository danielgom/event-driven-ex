package adapters

import (
	"context"
	"sync"
	"tickets/entities"
)

type PaymentsStub struct {
	lock    sync.Mutex
	Refunds []*entities.PaymentRefund
}

func (c *PaymentsStub) RefundPayment(_ context.Context, refundPayment *entities.PaymentRefund) error {
	c.lock.Lock()
	defer c.lock.Unlock()

	c.Refunds = append(c.Refunds, refundPayment)

	return nil
}
