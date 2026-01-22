package entities

import (
	"github.com/google/uuid"
	"time"
)

type Booking struct {
	BookingID       uuid.UUID `json:"booking_id" db:"booking_id"`
	ShowID          string    `json:"show_id" db:"show_id"`
	NumberOfTickets int       `json:"number_of_tickets" db:"number_of_tickets"`
	CustomerEmail   string    `json:"customer_email" db:"customer_email"`
}

type BookingMadeV1 struct {
	Header MessageHeader `json:"header"`

	NumberOfTickets int       `json:"number_of_tickets"`
	BookingID       uuid.UUID `json:"booking_id"`
	CustomerEmail   string    `json:"customer_email"`
	ShowID          string    `json:"show_id"`
}

func (b BookingMadeV1) IsInternal() bool {
	return false
}

type OpsTicket struct {
	PriceAmount   string `json:"price_amount"`   // from TicketBookingConfirmedV1 event
	PriceCurrency string `json:"price_currency"` // from TicketBookingConfirmedV1 event
	CustomerEmail string `json:"customer_email"` // from TicketBookingConfirmedV1 event

	ConfirmedAt time.Time `json:"confirmed_at"`
	RefundedAt  time.Time `json:"refunded_at"`

	PrintedAt       time.Time `json:"printed_at"`        // from TicketPrintedV1 event
	PrintedFileName string    `json:"printed_file_name"` // from TicketPrintedV1 event

	ReceiptIssuedAt time.Time `json:"receipt_issued_at"` // from TicketReceiptIssuedV1 event
	ReceiptNumber   string    `json:"receipt_number"`    // from TicketReceiptIssuedV1 event
}

type OpsBooking struct {
	BookingID uuid.UUID `json:"booking_id"` // from BookingMadeV1 event
	BookedAt  time.Time `json:"booked_at"`  // from BookingMadeV1 event

	Tickets map[string]OpsTicket `json:"tickets"` // Tickets added/updated by TicketBookingConfirmedV1, TicketRefundedV1, TicketPrintedV1, TicketReceiptIssuedV1

	LastUpdate time.Time `json:"last_update"` // updated when read model is updated
}
