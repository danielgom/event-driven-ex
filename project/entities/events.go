package entities

import (
	"github.com/google/uuid"
	"time"
)

type MessageHeader struct {
	ID             string    `json:"id"`
	PublishedAt    time.Time `json:"published_at"`
	IdempotencyKey string    `json:"idempotency_key"`
}

func NewMessageHeader() MessageHeader {
	return MessageHeader{
		ID:          uuid.NewString(),
		PublishedAt: time.Now().UTC(),
	}
}

func NewMessageHeaderWithIdempotencyKey(idempotencyKey string) MessageHeader {
	return MessageHeader{
		ID:             uuid.NewString(),
		PublishedAt:    time.Now().UTC(),
		IdempotencyKey: idempotencyKey,
	}
}

type TicketBookingConfirmedV1 struct {
	Header MessageHeader `json:"header"`

	BookingID     string `json:"booking_id"`
	TicketID      string `json:"ticket_id"`
	CustomerEmail string `json:"customer_email"`
	Price         Money  `json:"price"`
}

func (b TicketBookingConfirmedV1) IsInternal() bool {
	return false
}

type TicketBookingCanceledV1 struct {
	Header        MessageHeader `json:"header"`
	TicketID      string        `json:"ticket_id"`
	CustomerEmail string        `json:"customer_email"`
	Price         Money         `json:"price"`
}

func (b TicketBookingCanceledV1) IsInternal() bool {
	return false
}

type TicketPrintedV1 struct {
	Header MessageHeader `json:"header"`

	TicketID string `json:"ticket_id"`
	FileName string `json:"file_name"`
}

func (b TicketPrintedV1) IsInternal() bool {
	return false
}

type RawEvent struct {
	Header MessageHeader `json:"header"`

	EventID uuid.UUID
	Name    string
	Payload []byte
}
