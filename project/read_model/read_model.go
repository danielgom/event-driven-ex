package read_model

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"tickets/entities"
	"time"
)

type OpsBookingReadModel struct {
	db       *sqlx.DB
	eventBus *cqrs.EventBus
}

func NewOpsBookingReadModel(db *sqlx.DB, eventBus *cqrs.EventBus) *OpsBookingReadModel {
	if db == nil {
		panic("NewOpsBookingReadModel: db is nil")
	}

	if eventBus == nil {
		panic("NewOpsBookingReadModel: eventBus is nil")
	}

	return &OpsBookingReadModel{db: db, eventBus: eventBus}
}

func (r *OpsBookingReadModel) AllBookings() ([]entities.OpsBooking, error) {
	query := "SELECT payload FROM read_model_ops_bookings"
	var quaryArgs []any

	rows, err := r.db.Query(query, quaryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []entities.OpsBooking
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}

		var reservation entities.OpsBooking
		if err := json.Unmarshal(payload, &reservation); err != nil {
			return nil, err
		}

		result = append(result, reservation)
	}

	return result, nil
}

func (r *OpsBookingReadModel) AllBookingsByReceiptIssueDate(ctx context.Context, day string) ([]entities.OpsBooking, error) {
	const query = `
		SELECT payload FROM read_model_ops_bookings 
			WHERE booking_id IN (
			    SELECT booking_id FROM (
			        SELECT booking_id, 
			            DATE(jsonb_path_query(payload, '$.tickets.*.receipt_issued_at')::text) as receipt_issued_at 
			        FROM 
			            read_model_ops_bookings
			    ) bookings_within_date 
			    WHERE receipt_issued_at = $1
			)
	`

	rows, err := r.db.QueryContext(ctx, query, day)
	if err != nil {
		return nil, fmt.Errorf("query bookings by receipt issue date: %w", err)
	}
	defer rows.Close()

	var out []entities.OpsBooking
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan payload: %w", err)
		}
		var ob entities.OpsBooking
		if err := json.Unmarshal(payload, &ob); err != nil {
			return nil, fmt.Errorf("unmarshal ops booking: %w", err)
		}
		out = append(out, ob)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	return out, nil
}

func (r *OpsBookingReadModel) ReservationReadModel(ctx context.Context, bookingID string) (entities.OpsBooking, error) {
	return r.findReadModelByBookingID(ctx, bookingID, r.db)
}

func (r *OpsBookingReadModel) OnBookingMade(ctx context.Context, bookingMade *entities.BookingMadeV1) error {
	readModel := entities.OpsBooking{
		BookingID:  bookingMade.BookingID,
		Tickets:    nil,
		LastUpdate: time.Now(),
		BookedAt:   bookingMade.Header.PublishedAt,
	}

	err := r.createReadModel(ctx, &readModel)
	if err != nil {
		return fmt.Errorf("could not create read model: %w", err)
	}

	return nil
}

func (r *OpsBookingReadModel) OnTicketReceiptIssued(ctx context.Context, event *entities.TicketReceiptIssuedV1) error {
	return r.updateReadModelByTicketID(
		ctx,
		event.TicketID,
		func(ticket entities.OpsTicket) (entities.OpsTicket, error) {
			ticket.ReceiptNumber = event.ReceiptNumber
			ticket.ReceiptIssuedAt = event.IssuedAt
			return ticket, nil
		},
	)
}

func (r *OpsBookingReadModel) OnTicketBookingConfirmed(ctx context.Context, event *entities.TicketBookingConfirmedV1) error {
	return r.updateReadModelByBookingID(
		ctx,
		event.BookingID,
		func(rm entities.OpsBooking) (entities.OpsBooking, error) {
			ticket, ok := rm.Tickets[event.TicketID]
			if !ok {
				log.FromContext(ctx).With("ticket_id", event.TicketID).Debug("Creating ticket read model for ticket %s")
			}

			ticket.PriceAmount = event.Price.Amount
			ticket.PriceCurrency = event.Price.Currency
			ticket.CustomerEmail = event.CustomerEmail
			ticket.ConfirmedAt = event.Header.PublishedAt
			rm.Tickets[event.TicketID] = ticket

			return rm, nil
		},
	)
}

func (r *OpsBookingReadModel) OnTicketPrinted(ctx context.Context, event *entities.TicketPrintedV1) error {
	return r.updateReadModelByTicketID(
		ctx,
		event.TicketID,
		func(ticket entities.OpsTicket) (entities.OpsTicket, error) {
			ticket.PrintedAt = event.Header.PublishedAt
			ticket.PrintedFileName = event.FileName
			return ticket, nil
		},
	)
}

func (r *OpsBookingReadModel) OnTicketRefunded(ctx context.Context, event *entities.TicketRefundedV1) error {
	return r.updateReadModelByTicketID(
		ctx,
		event.TicketID,
		func(ticket entities.OpsTicket) (entities.OpsTicket, error) {
			ticket.RefundedAt = event.Header.PublishedAt
			return ticket, nil
		},
	)
}

func (r *OpsBookingReadModel) createReadModel(
	ctx context.Context,
	booking *entities.OpsBooking,
) (err error) {
	payload, err := json.Marshal(booking)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO 
		    read_model_ops_bookings (payload, booking_id)
		VALUES
			($1, $2)
		ON CONFLICT (booking_id) DO NOTHING; -- read model may be already updated by another event - we don't want to override
`, payload, booking.BookingID)

	if err != nil {
		return fmt.Errorf("could not create read model: %w", err)
	}

	return nil
}

func (r *OpsBookingReadModel) updateReadModelByBookingID(
	ctx context.Context,
	bookingID string,
	updateFunc func(ticket entities.OpsBooking) (entities.OpsBooking, error),
) (err error) {
	return updateInTx(
		ctx,
		r.db,
		sql.LevelRepeatableRead,
		func(ctx context.Context, tx *sqlx.Tx) error {
			rm, err := r.findReadModelByBookingID(ctx, bookingID, tx)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("read model for booking %s not exist yet", bookingID)
			} else if err != nil {
				return fmt.Errorf("could not find read model: %w", err)
			}

			updatedRm, err := updateFunc(rm)
			if err != nil {
				return err
			}

			err = r.updateReadModel(ctx, tx, updatedRm)
			if err != nil {
				return err
			}

			return r.eventBus.Publish(ctx, &entities.InternalOpsReadModelUpdated{
				Header:    entities.NewMessageHeader(),
				BookingID: uuid.MustParse(bookingID),
			})
		},
	)
}

func (r *OpsBookingReadModel) updateReadModelByTicketID(
	ctx context.Context,
	ticketID string,
	updateFunc func(ticket entities.OpsTicket) (entities.OpsTicket, error),
) (err error) {
	return updateInTx(
		ctx,
		r.db,
		sql.LevelRepeatableRead,
		func(ctx context.Context, tx *sqlx.Tx) error {
			rm, err := r.findReadModelByTicketID(ctx, ticketID, tx)
			if errors.Is(err, sql.ErrNoRows) {
				// events arrived out of order - it should spin until the read model is created
				return fmt.Errorf("read model for ticket %s not exist yet", ticketID)
			} else if err != nil {
				return fmt.Errorf("could not find read model: %w", err)
			}

			ticket, _ := rm.Tickets[ticketID]

			updatedRm, err := updateFunc(ticket)
			if err != nil {
				return err
			}

			rm.Tickets[ticketID] = updatedRm

			return r.updateReadModel(ctx, tx, rm)
		},
	)
}

func (r *OpsBookingReadModel) updateReadModel(
	ctx context.Context,
	tx *sqlx.Tx,
	rm entities.OpsBooking,
) error {
	rm.LastUpdate = time.Now()

	payload, err := json.Marshal(rm)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO 
			read_model_ops_bookings (payload, booking_id)
		VALUES
			($1, $2)
		ON CONFLICT (booking_id) DO UPDATE SET payload = excluded.payload;
		`, payload, rm.BookingID)
	if err != nil {
		return fmt.Errorf("could not update read model: %w", err)
	}

	return nil
}

func (r *OpsBookingReadModel) findReadModelByTicketID(ctx context.Context, ticketID string, db dbExecutor) (entities.OpsBooking, error) {
	var payload []byte

	err := db.QueryRowContext(
		ctx,
		"SELECT payload FROM read_model_ops_bookings WHERE payload::jsonb -> 'tickets' ? $1",
		ticketID,
	).Scan(&payload)
	if err != nil {
		return entities.OpsBooking{}, err
	}

	return r.unmarshalReadModelFromDB(payload)
}

func (r *OpsBookingReadModel) findReadModelByBookingID(ctx context.Context, bookingID string, db dbExecutor) (entities.OpsBooking, error) {
	var payload []byte

	err := db.QueryRowContext(
		ctx,
		"SELECT payload FROM read_model_ops_bookings WHERE booking_id = $1",
		bookingID,
	).Scan(&payload)
	if err != nil {
		return entities.OpsBooking{}, err
	}

	return r.unmarshalReadModelFromDB(payload)
}

func (r *OpsBookingReadModel) unmarshalReadModelFromDB(payload []byte) (entities.OpsBooking, error) {
	var dbReadModel entities.OpsBooking
	if err := json.Unmarshal(payload, &dbReadModel); err != nil {
		return entities.OpsBooking{}, err
	}

	if dbReadModel.Tickets == nil {
		dbReadModel.Tickets = map[string]entities.OpsTicket{}
	}

	return dbReadModel, nil
}

func updateInTx(
	ctx context.Context,
	dbb *sqlx.DB,
	isolation sql.IsolationLevel,
	fn func(ctx context.Context, tx *sqlx.Tx) error,
) (err error) {
	txx, err := dbb.BeginTxx(ctx, &sql.TxOptions{
		Isolation: isolation,
	})
	if err != nil {
		return fmt.Errorf("could not begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			if rollbackErr := txx.Rollback(); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}

			return
		}

		err = txx.Commit()
	}()

	return fn(ctx, txx)
}

type dbExecutor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
