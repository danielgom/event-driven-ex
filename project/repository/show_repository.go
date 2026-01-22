package repository

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"tickets/entities"
)

type ShowRepository struct {
	db *pgxpool.Pool
}

func NewShowRepository(db *pgxpool.Pool) *ShowRepository {
	if db == nil {
		panic("NewShowRepository: db is nil")
	}

	return &ShowRepository{db: db}
}

func (s *ShowRepository) AddShow(ctx context.Context, show *entities.Show) error {
	_, err := s.db.Exec(ctx, `INSERT INTO shows(show_id, dead_nation_id, number_of_tickets, start_time, title, venue) VALUES ($1, $2, $3, $4, $5, $6)`,
		show.ShowID, show.DeadNationID, show.NumberOfTickets, show.StartTime, show.Title, show.Venue)
	if err != nil {
		return fmt.Errorf("failed to add show: %w", err)
	}

	return nil
}

func (s *ShowRepository) ShowByID(ctx context.Context, showID string) (*entities.Show, error) {
	var show entities.Show
	err := s.db.QueryRow(ctx, `SELECT show_id, dead_nation_id, number_of_tickets, start_time, title, venue FROM shows WHERE show_id = $1`, showID).
		Scan(&show.ShowID, &show.DeadNationID, &show.NumberOfTickets, &show.StartTime, &show.Title, &show.Venue)
	if err != nil {
		return nil, fmt.Errorf("failed to query show by id: %w", err)
	}

	return &show, nil
}
