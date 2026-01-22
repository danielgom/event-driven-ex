package adapters

import (
	"context"
	"sync"
	"tickets/entities"
	"time"
)

type ReceiptsServiceClientStub struct {
	lock           sync.Mutex
	IssueReceipts  map[string]*entities.IssueReceiptRequest
	VoidedReceipts []*entities.VoidReceipt
}

func (r *ReceiptsServiceClientStub) IssueReceipt(_ context.Context, request *entities.IssueReceiptRequest) (*entities.IssueReceiptResponse, error) {
	r.lock.Lock()
	defer r.lock.Unlock()

	r.IssueReceipts[request.IdempotencyKey] = request

	return &entities.IssueReceiptResponse{
		ReceiptNumber: "mocked-receipt-number",
		IssuedAt:      time.Now(),
	}, nil
}

func (r *ReceiptsServiceClientStub) RefundReceipt(_ context.Context, command *entities.VoidReceipt) error {
	r.lock.Lock()
	defer r.lock.Unlock()

	r.VoidedReceipts = append(r.VoidedReceipts, command)

	return nil
}
