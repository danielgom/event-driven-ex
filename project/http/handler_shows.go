package http

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"net/http"
	"tickets/entities"
	"time"
)

type AddShowRequest struct {
	DeadNationID    uuid.UUID `json:"dead_nation_id"`
	NumberOfTickets int       `json:"number_of_tickets"`
	StartTime       time.Time `json:"start_time"`
	Title           string    `json:"title"`
	Venue           string    `json:"venue"`
}

func (h Handler) AddShow(c echo.Context) error {
	ctx := c.Request().Context()

	var request AddShowRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	showID, err := uuid.NewUUID()
	if err != nil {
		return err
	}
	show := &entities.Show{
		ShowID:          showID,
		DeadNationID:    request.DeadNationID,
		NumberOfTickets: request.NumberOfTickets,
		StartTime:       request.StartTime,
		Title:           request.Title,
		Venue:           request.Venue,
	}

	err = h.showRepository.AddShow(ctx, show)
	if err != nil {
		return fmt.Errorf("failed to add show: %w", err)
	}

	err = c.JSON(http.StatusCreated, map[string]string{
		"show_id": showID.String(),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal add show response: %w", err)
	}

	return nil
}
