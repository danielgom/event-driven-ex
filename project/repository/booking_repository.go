package repository

import (
	"context"
	sqll "database/sql"
	"fmt"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"net/http"
	"tickets/entities"
	"tickets/message/event"
	"tickets/message/event/outbox"
)

type BookingRepository struct {
	db  *pgxpool.Pool
	dbb *sqlx.DB
}

func NewBookingRepository(db *pgxpool.Pool, dbb *sqlx.DB) *BookingRepository {
	if db == nil {
		panic("NewShowRepository: db is nil")
	}

	if dbb == nil {
		panic("NewShowRepository: dbb is nil")
	}

	return &BookingRepository{db: db, dbb: dbb}
}

func (s *BookingRepository) AddBooking(ctx context.Context, booking *entities.Booking) error {
	err := updateInTx(ctx, s.dbb, sqll.LevelSerializable,
		func(ctx context.Context, tx *sqlx.Tx) error {
			availableSeats := 0
			err := tx.GetContext(ctx, &availableSeats, `
				SELECT
					number_of_tickets AS available_seats
				FROM
					shows
				WHERE
					show_id = $1
			`, booking.ShowID)
			if err != nil {
				return fmt.Errorf("failed to get available seats: %w", err)
			}

			alreadyBookedSeats := 0
			err = tx.GetContext(ctx, &alreadyBookedSeats, `
				SELECT
					COALESCE(SUM(number_of_tickets), 0) AS already_booked_seats
				FROM
					bookings
				WHERE
					show_id = $1
			`, booking.ShowID)
			if err != nil {
				return fmt.Errorf("failed to get already booked seats: %w", err)
			}

			if availableSeats-alreadyBookedSeats < booking.NumberOfTickets {
				return echo.NewHTTPError(http.StatusBadRequest, "not enough seats available")
			}

			_, err = tx.NamedExecContext(ctx, `INSERT INTO bookings(booking_id, show_id, number_of_tickets, customer_email) 
				VALUES (:booking_id, :show_id, :number_of_tickets, :customer_email)`,
				booking)
			if err != nil {
				return fmt.Errorf("failed to insert ticket in db: %w", err)
			}

			var outBoxPublisher *forwarder.Publisher
			outBoxPublisher, err = outbox.NewPublisherForTx(ctx, tx)
			if err != nil {
				return fmt.Errorf("failed to create outbox publisher: %w", err)
			}

			bus := event.NewEventBus(outBoxPublisher)

			bookingMade := entities.BookingMadeV1{
				Header:          entities.NewMessageHeader(),
				BookingID:       booking.BookingID,
				ShowID:          booking.ShowID,
				NumberOfTickets: booking.NumberOfTickets,
				CustomerEmail:   booking.CustomerEmail,
			}

			err = bus.Publish(ctx, bookingMade)
			if err != nil {
				return fmt.Errorf("failed to publish booking made event: %w", err)
			}

			return nil
		})
	if err != nil {
		return fmt.Errorf("failed to complete booking transaction: %w", err)
	}

	return nil
}
