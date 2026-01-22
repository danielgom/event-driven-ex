package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq"
	"tickets/entities"
)

type EventDataLakeRepository struct {
	conn *pgxpool.Pool
}

func NewEventDataLakeRepository(dbPool *pgxpool.Pool) *EventDataLakeRepository {
	if dbPool == nil {
		panic("NewTicketRepository: dbPool is nil")
	}
	return &EventDataLakeRepository{conn: dbPool}
}

func (t *EventDataLakeRepository) StoreEvent(ctx context.Context, event *entities.RawEvent) error {
	_, err := t.conn.Exec(ctx, `INSERT INTO events (event_id, published_at, event_name, event_payload) VALUES ($1, $2, $3, $4)`,
		event.EventID, event.Header.PublishedAt, event.Name, event.Payload)
	if err != nil {
		return fmt.Errorf("failed to store raw event: %w", err)
	}

	var postgresError *pq.Error
	if errors.As(err, &postgresError) && postgresError.Code == "unique_violation" {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to store raw event: %w", err)
	}

	return nil

}
