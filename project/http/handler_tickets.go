package http

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"net/http"
	"tickets/entities"
)

type TicketsStatusRequest struct {
	Tickets []TicketStatusRequest `json:"tickets"`
}

type TicketStatusRequest struct {
	BookingID     string         `json:"booking_id"`
	TicketID      string         `json:"ticket_id"`
	Status        string         `json:"status"`
	Price         entities.Money `json:"price"`
	CustomerEmail string         `json:"customer_email"`
}

func (h Handler) PostTicketsStatus(c echo.Context) error {
	var request TicketsStatusRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	idempotencyKey := c.Request().Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "idempotency key is missing")
	}

	for _, ticket := range request.Tickets {
		ticketIdempotencyKey := fmt.Sprintf("%s-%s", idempotencyKey, ticket.TicketID)

		if ticket.Status == "confirmed" {
			ticketBookingConfirmed := entities.TicketBookingConfirmedV1{
				Header:        entities.NewMessageHeaderWithIdempotencyKey(ticketIdempotencyKey),
				BookingID:     ticket.BookingID,
				TicketID:      ticket.TicketID,
				CustomerEmail: ticket.CustomerEmail,
				Price:         ticket.Price,
			}
			err = h.eventBus.Publish(c.Request().Context(), ticketBookingConfirmed)
			if err != nil {
				return fmt.Errorf("failed to publish ticket status: %w", err)
			}
		}

		if ticket.Status == "canceled" {
			ticketBookingCanceled := entities.TicketBookingCanceledV1{
				Header:        entities.NewMessageHeaderWithIdempotencyKey(ticketIdempotencyKey),
				TicketID:      ticket.TicketID,
				CustomerEmail: ticket.CustomerEmail,
				Price:         ticket.Price,
			}
			err = h.eventBus.Publish(c.Request().Context(), ticketBookingCanceled)
			if err != nil {
				return fmt.Errorf("failed to publish ticket status: %w", err)
			}
		}
	}

	return c.NoContent(http.StatusOK)
}

func (h Handler) GetAllTickets(c echo.Context) error {
	tickets, err := h.ticketRepository.FindAll(c.Request().Context())
	if err != nil {
		return fmt.Errorf("failed to get all tickets: %w", err)
	}

	err = c.JSON(http.StatusOK, tickets)
	if err != nil {
		return fmt.Errorf("failed to marshal tickets: %w", err)
	}

	return nil
}

func (h Handler) TicketRefund(c echo.Context) error {
	ticketID := c.Param("ticket_id")
	err := h.commandBus.Send(c.Request().Context(), &entities.RefundTicketV1{
		Header:   entities.NewMessageHeaderWithIdempotencyKey(uuid.NewString()),
		TicketID: ticketID,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to send refund ticket command")
	}

	return c.NoContent(http.StatusAccepted)
}
