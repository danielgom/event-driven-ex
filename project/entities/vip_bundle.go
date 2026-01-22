package entities

import "github.com/google/uuid"

type VipBundleID struct {
	uuid.UUID
}
type VipBundle struct {
	VipBundleID     VipBundleID `json:"vip_bundle_id" db:"vip_bundle_id"`
	BookingID       uuid.UUID   `json:"booking_id" db:"booking_id"`
	ShowID          uuid.UUID   `json:"show_id"`
	InboundFlightID uuid.UUID   `json:"inbound_flight_id"`
	CustomerEmail   string      `json:"customer_email"`
	NumberOfTickets int         `json:"number_of_tickets"`
	Passengers      []string    `json:"passengers"`

	IsFinalized bool `json:"is_finalized"`
	Failed      bool `json:"failed"`
}

type VipBundleInitializedV1 struct {
	Header MessageHeader `json:"header"`

	VipBundleID VipBundleID `json:"vip_bundle_id"`
}
