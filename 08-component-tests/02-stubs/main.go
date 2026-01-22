package main

import (
	"context"
	"sync"
)

type IssueReceiptRequest struct {
	TicketID string `json:"ticket_id"`
	Price    Money  `json:"price"`
}

type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type ReceiptsService interface {
	IssueReceipt(ctx context.Context, request IssueReceiptRequest) error
}

type ReceiptsServiceStub struct {
	mu             sync.Mutex
	IssuedReceipts []IssueReceiptRequest
}

func (r *ReceiptsServiceStub) IssueReceipt(_ context.Context, request IssueReceiptRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.IssuedReceipts = append(r.IssuedReceipts, request)
	return nil
}
