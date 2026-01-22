package repository

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"tickets/entities"
)

var errTicketNotFound = fmt.Errorf("ticket not found")

type TicketRepository struct {
	conn *pgxpool.Pool
}

func NewTicketRepository(dbPool *pgxpool.Pool) *TicketRepository {
	if dbPool == nil {
		panic("NewTicketRepository: dbPool is nil")
	}
	return &TicketRepository{conn: dbPool}
}

func (t *TicketRepository) StoreTicket(ctx context.Context, ticket *entities.Ticket) error {
	_, err := t.conn.Exec(ctx, `INSERT INTO tickets (ticket_id, price_amount, price_currency, customer_email) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		ticket.TicketID, ticket.Price.Amount, ticket.Price.Currency, ticket.CustomerEmail)
	if err != nil {
		return fmt.Errorf("failed to store ticket: %w", err)
	}

	return nil

}

func (t *TicketRepository) DeleteTicket(ctx context.Context, ticketID string) error {
	res, err := t.conn.Exec(ctx, `UPDATE tickets SET deleted_at = now() WHERE ticket_id = $1`, ticketID)
	if err != nil {
		return fmt.Errorf("failed to delete ticket: %w", err)
	}

	if res.RowsAffected() == 0 {
		return errTicketNotFound
	}

	return nil
}

func (t *TicketRepository) FindAll(ctx context.Context) ([]*entities.Ticket, error) {
	rows, err := t.conn.Query(ctx, `SELECT ticket_id, price_amount, price_currency, customer_email FROM tickets WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("failed to query all tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]*entities.Ticket, 0)
	for rows.Next() {
		var ticket entities.Ticket
		err := rows.Scan(&ticket.TicketID, &ticket.Price.Amount, &ticket.Price.Currency, &ticket.CustomerEmail)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ticket rows: %w", err)
		}
		tickets = append(tickets, &ticket)
	}

	return tickets, nil
}
