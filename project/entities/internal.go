package entities

import "github.com/google/uuid"

type Event interface {
	IsInternal() bool
}

type InternalOpsReadModelUpdated struct {
	Header MessageHeader `json:"header"`

	BookingID uuid.UUID `json:"booking_id"`
}

func (i *InternalOpsReadModelUpdated) IsInternal() bool {
	return true
}
