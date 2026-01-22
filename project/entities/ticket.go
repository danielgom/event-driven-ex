package entities

import "time"

type Ticket struct {
	TicketID      string `json:"ticket_id"`
	CustomerEmail string `json:"customer_email"`
	Price         Money  `json:"price"`
}

type RefundTicketV1 struct {
	Header MessageHeader `json:"header"`

	TicketID string `json:"ticket_id"`
}

func (b RefundTicketV1) IsInternal() bool {
	return false
}

type TicketReceiptIssuedV1 struct {
	Header MessageHeader `json:"header"`

	TicketID      string `json:"ticket_id"`
	ReceiptNumber string `json:"receipt_number"`

	IssuedAt time.Time `json:"issued_at"`
}

func (b TicketReceiptIssuedV1) IsInternal() bool {
	return false
}

type TicketRefundedV1 struct {
	Header MessageHeader `json:"header"`

	TicketID string `json:"ticket_id"`
}

func (b TicketRefundedV1) IsInternal() bool {
	return false
}
