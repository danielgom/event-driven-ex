package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"testing"
	"tickets/adapters"
	"tickets/entities"
	ticketsHttp "tickets/http"
	mess "tickets/message"
	"tickets/repository"
	"tickets/schema/db"
	"tickets/service"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComponent(t *testing.T) {
	// place for your tests!
	ctx := context.TODO()
	pool, err := db.NewDbConnectionPool(ctx)
	require.NoError(t, err)
	require.NotNil(t, pool)

	defer pool.Close()

	client := mess.NewRedisClient()
	defer func() {
		err = client.Close()
		require.NoError(t, err)
	}()

	spreadSheetsAPI := &adapters.SpreadsheetsAPIClientStub{}
	receiptsService := &adapters.ReceiptsServiceClientStub{IssueReceipts: make(map[string]*entities.IssueReceiptRequest)}
	fileApi := &adapters.FileAPIClientStub{}

	go func() {
		svc := service.New(pool, fileApi, spreadSheetsAPI, receiptsService)
		assert.NoError(t, svc.Run(ctx))
	}()

	waitForHttpServer(t)

	ticket := ticketsHttp.TicketStatusRequest{
		TicketID:      uuid.NewString(),
		Status:        "confirmed",
		Price:         entities.Money{Amount: "50.30", Currency: "USD"},
		CustomerEmail: "myexample@example.com",
	}

	idempotencyKey := uuid.NewString()

	for range 3 {
		sendTicketStatus(t, ticketsHttp.TicketsStatusRequest{Tickets: []ticketsHttp.TicketStatusRequest{ticket}}, idempotencyKey)
	}
	assertTicketPrinted(t, fileApi, ticket)
	assertRowToSheetAdded(t, spreadSheetsAPI, ticket, "tickets-to-print")
	assertTicketStoredInRepository(t, pool, ticket)

	ticket.Status = "canceled"
	sendTicketStatus(t, ticketsHttp.TicketsStatusRequest{
		Tickets: []ticketsHttp.TicketStatusRequest{ticket},
	}, uuid.NewString())

	assertRowToSheetAdded(t, spreadSheetsAPI, ticket, "tickets-to-refund")

}

func assertTicketStoredInRepository(t *testing.T, pool *pgxpool.Pool, ticket ticketsHttp.TicketStatusRequest) {
	t.Helper()
	ticketRepository := repository.NewTicketRepository(pool)
	require.Eventually(t,
		func() bool {
			tickets, err := ticketRepository.FindAll(context.TODO())
			if err != nil {
				return false
			}

			for _, ts := range tickets {
				if ts.TicketID == ts.TicketID {
					return true
				}
			}

			return false
		},
		10*time.Second,
		100*time.Millisecond,
	)
}

func assertRowToSheetAdded(t *testing.T, spreadSheetsApi *adapters.SpreadsheetsAPIClientStub, ticket ticketsHttp.TicketStatusRequest, sheetName string) {
	t.Helper()

	require.EventuallyWithT(
		t,
		func(collect *assert.CollectT) {
			rows, ok := spreadSheetsApi.Rows[sheetName]
			if !assert.True(collect, ok, "sheet %s not found", sheetName) {
				return
			}

			var ticketRow []string
			for _, row := range rows {
				for _, col := range row {
					if col == ticket.TicketID {
						ticketRow = row
						break
					}
				}
			}

			if !assert.NotEmptyf(t, ticketRow, "ticket %s not found in sheet %s", ticket.TicketID, sheetName) {
				return
			}

			expectedRow := []string{
				ticket.TicketID,
				ticket.CustomerEmail,
				ticket.Price.Amount,
				ticket.Price.Currency,
			}

			require.Equal(t, expectedRow, ticketRow)

		},
		10*time.Second,
		100*time.Millisecond,
	)
}

func assertTicketPrinted(t *testing.T, fileApi *adapters.FileAPIClientStub, ticket ticketsHttp.TicketStatusRequest) {
	t.Helper()
	require.EventuallyWithT(t,
		func(collect *assert.CollectT) {
			content, err := fileApi.DownloadFile(context.TODO(), ticket.TicketID+"-ticket.html")
			if !assert.NoError(t, err) {
				return
			}

			if assert.NotEmpty(t, content) {
				return
			}

			require.Contains(t, content, ticket.TicketID)

		},
		10*time.Second,
		100*time.Millisecond,
	)
}

func sendTicketStatus(t *testing.T, ticket ticketsHttp.TicketsStatusRequest, idempotencyKey string) {
	t.Helper()
	b, err := json.Marshal(ticket)
	require.NoError(t, err)

	correlationID := uuid.NewString()
	request, err := http.NewRequest(http.MethodPost, "http://localhost:8080/tickets-status", bytes.NewBuffer(b))
	require.NoError(t, err)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Correlation-ID", correlationID)
	request.Header.Set("Idempotency-Key", idempotencyKey)

	resp, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func waitForHttpServer(t *testing.T) {
	t.Helper()

	require.EventuallyWithT(
		t,
		func(t *assert.CollectT) {
			resp, err := http.Get("http://localhost:8080/health")
			if !assert.NoError(t, err) {
				return
			}
			defer resp.Body.Close()

			if assert.Less(t, resp.StatusCode, 300, "API not ready, http status: %d", resp.StatusCode) {
				return
			}
		},
		time.Second*10,
		time.Millisecond*50,
	)
}
