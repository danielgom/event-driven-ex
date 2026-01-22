package db

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"sync"
	"testing"
	"tickets/entities"
	"tickets/repository"
	"tickets/schema/db"
)

var (
	dbPool *pgxpool.Pool
	once   sync.Once
)

func getDbPool() *pgxpool.Pool {
	once.Do(func() {
		ctx := context.TODO()
		var err error
		dbPool, err = db.NewDbConnectionPool(ctx)
		if err != nil {
			panic(err)
		}
	})

	return dbPool
}

func TestTicketRepositoryAddIdempotency(t *testing.T) {
	ctx := context.TODO()
	dbP := getDbPool()

	ticketRepository := repository.NewTicketRepository(dbP)

	ticketToAdd := &entities.Ticket{
		TicketID:      uuid.NewString(),
		CustomerEmail: "foo@bar.com",
		Price: entities.Money{
			Amount:   "10.00",
			Currency: "USD",
		},
	}

	for range 2 {
		err := ticketRepository.StoreTicket(ctx, ticketToAdd)
		require.NoError(t, err)

		all, err := ticketRepository.FindAll(ctx)
		require.NoError(t, err)
		require.Len(t, all, 1)
		require.Equal(t, ticketToAdd, all[0])
	}
}
