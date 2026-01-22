package http

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"net/http"
	"tickets/entities"
)

type VipBundleID struct {
	uuid.UUID
}

type AddBookingRequest struct {
	ShowID          string `json:"show_id"`
	NumberOfTickets int    `json:"number_of_tickets"`
	CustomerEmail   string `json:"customer_email"`
}

func (h Handler) AddBooking(c echo.Context) error {
	ctx := c.Request().Context()

	var request AddBookingRequest
	err := c.Bind(&request)
	if err != nil {
		return fmt.Errorf("failed to bind booking request: %w", err)
	}

	bookingID, err := uuid.NewUUID()
	if err != nil {
		return fmt.Errorf("failed to generate booking id: %w", err)
	}

	booking := &entities.Booking{
		ShowID:          request.ShowID,
		BookingID:       bookingID,
		NumberOfTickets: request.NumberOfTickets,
		CustomerEmail:   request.CustomerEmail,
	}

	err = h.bookingRepository.AddBooking(ctx, booking)
	if err != nil {
		return fmt.Errorf("failed to add booking: %w", err)
	}

	err = c.JSON(http.StatusCreated, map[string]string{
		"booking_id": booking.BookingID.String(),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal add booking response: %w", err)
	}

	return nil
}

func (h Handler) GetAllBookings(c echo.Context) error {
	receiptIssueDate := c.QueryParams().Get("receipt_issue_date")

	var bookings []entities.OpsBooking
	var err error

	if receiptIssueDate != "" {
		bookings, err = h.opsReadModel.AllBookingsByReceiptIssueDate(c.Request().Context(), receiptIssueDate)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get all bookings by receipt issue date", receiptIssueDate)
		}
	} else {
		bookings, err = h.opsReadModel.AllBookings()
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get all bookings")
		}
	}

	return c.JSON(http.StatusOK, bookings)
}

func (h Handler) GetBookingByID(c echo.Context) error {
	bookingID := c.Param("id")

	booking, err := h.opsReadModel.ReservationReadModel(c.Request().Context(), bookingID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get booking by id", bookingID)
	}

	return c.JSON(http.StatusOK, booking)
}
