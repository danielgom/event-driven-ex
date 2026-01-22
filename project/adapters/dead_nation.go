package adapters

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/dead_nation"
	"net/http"
)

type DeadNationClient struct {
	clients *clients.Clients
}

func NewDeadNationClient(clients *clients.Clients) *DeadNationClient {
	if clients == nil {
		panic("NewDeadNationClient: clients is nil")
	}

	return &DeadNationClient{clients: clients}
}

func (d *DeadNationClient) PostTicketBookingWithResponse(ctx context.Context, request *dead_nation.PostTicketBookingRequest) error {
	response, err := d.clients.DeadNation.PostTicketBookingWithResponse(ctx, *request)
	if err != nil {
		return fmt.Errorf("failed to post ticket booking: %w", err)
	}

	if response.StatusCode() != http.StatusOK {
		return fmt.Errorf("failed to post booking to dead nation: unexpected status code %d", response.StatusCode())
	}

	return nil
}
