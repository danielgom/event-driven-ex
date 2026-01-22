package http

import (
	libHttp "github.com/ThreeDotsLabs/go-event-driven/v2/common/http"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/labstack/echo/v4"
	"net/http"
)

func NewHttpRouter(
	eventBus *cqrs.EventBus,
	commandBus *cqrs.CommandBus,
	ticketRepository TicketRepository,
	showRepository ShowRepository,
	bookingRepository BookingRepository,
	opsReadModel OpsBookingReadModel,
	vipBundleRepository VipBundleRepository,
) *echo.Echo {
	e := libHttp.NewEcho()

	handler := Handler{
		eventBus:            eventBus,
		commandBus:          commandBus,
		ticketRepository:    ticketRepository,
		showRepository:      showRepository,
		bookingRepository:   bookingRepository,
		opsReadModel:        opsReadModel,
		vipBundleRepository: vipBundleRepository,
	}

	ops := e.Group("/ops")
	ops.GET("/bookings", handler.GetAllBookings)
	ops.GET("/bookings/:id", handler.GetBookingByID)

	e.POST("/tickets-status", handler.PostTicketsStatus)
	e.POST("/shows", handler.AddShow)
	e.POST("/book-tickets", handler.AddBooking)
	e.POST("/book-vip-bundle", handler.PostVipBundle)
	e.GET("/tickets", handler.GetAllTickets)
	e.PUT("/ticket-refund/:ticket_id", handler.TicketRefund)
	e.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	return e
}
