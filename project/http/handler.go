package http

import (
	"context"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"tickets/entities"
)

type Handler struct {
	ticketRepository    TicketRepository
	eventBus            *cqrs.EventBus
	commandBus          *cqrs.CommandBus
	showRepository      ShowRepository
	bookingRepository   BookingRepository
	vipBundleRepository VipBundleRepository
	opsReadModel        OpsBookingReadModel
}

type TicketRepository interface {
	FindAll(ctx context.Context) ([]*entities.Ticket, error)
}

type ShowRepository interface {
	AddShow(ctx context.Context, show *entities.Show) error
}

type BookingRepository interface {
	AddBooking(ctx context.Context, booking *entities.Booking) error
}

type OpsBookingReadModel interface {
	AllBookings() ([]entities.OpsBooking, error)
	ReservationReadModel(ctx context.Context, bookingID string) (entities.OpsBooking, error)
	AllBookingsByReceiptIssueDate(ctx context.Context, day string) ([]entities.OpsBooking, error)
}

type VipBundleRepository interface {
	Add(ctx context.Context, vipBundle entities.VipBundle) error
}
