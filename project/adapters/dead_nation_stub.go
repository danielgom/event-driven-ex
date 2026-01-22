package adapters

import (
	"context"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/dead_nation"
	"sync"
)

type DeadNationClientStub struct {
	lock               sync.Mutex
	DeadNationBookings []*dead_nation.PostTicketBookingRequest
}

func (d *DeadNationClientStub) PostTicketBookingWithResponse(_ context.Context, request *dead_nation.PostTicketBookingRequest) error {
	d.lock.Lock()
	defer d.lock.Unlock()

	d.DeadNationBookings = append(d.DeadNationBookings, request)

	return nil
}
