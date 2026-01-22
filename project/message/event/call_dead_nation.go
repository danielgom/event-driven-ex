package event

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/dead_nation"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"tickets/entities"
)

func (h *Handler) AddBookingToDeadNation(ctx context.Context, booking *entities.BookingMadeV1) error {
	log.FromContext(ctx).Info("Adding booking to dead nation")

	show, err := h.showRepository.ShowByID(ctx, booking.ShowID)
	if err != nil {
		return fmt.Errorf("failed to get show by id: %w", err)
	}

	err = h.deadNationClient.PostTicketBookingWithResponse(ctx, &dead_nation.PostTicketBookingRequest{
		BookingId:       booking.BookingID,
		CustomerAddress: booking.CustomerEmail,
		EventId:         show.DeadNationID,
		NumberOfTickets: booking.NumberOfTickets,
	})

	if err != nil {
		return fmt.Errorf("failed to post booking to dead nation: %w", err)
	}

	return nil
}
