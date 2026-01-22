package main

import (
	"context"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"log/slog"
	"net/http"
	"os"
	"tickets/adapters"
	"tickets/schema/db"
	"tickets/service"
)

func main() {
	log.Init(slog.LevelInfo)

	apiClients, err := clients.NewClients(os.Getenv("GATEWAY_ADDR"), func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Correlation-Id", log.CorrelationIDFromContext(ctx))
		return nil
	})
	if err != nil {
		panic(err)
	}

	spreadsheetsAPI := adapters.NewSpreadsheetsAPIClient(apiClients)
	receiptsService := adapters.NewReceiptsServiceClient(apiClients)
	fileApi := adapters.NewFilesApiClient(apiClients)
	deadNationClient := adapters.NewDeadNationClient(apiClients)
	paymentsService := adapters.NewPaymentsServiceClient(apiClients)

	ctx := context.Background()
	dbPool, err := db.NewDbConnectionPool(ctx)
	if err != nil {
		panic(err)
	}

	sqlxPool, err := db.NewSQLXConnectionPool(ctx)
	if err != nil {
		panic(err)
	}

	err = service.New(dbPool, sqlxPool, fileApi, spreadsheetsAPI, receiptsService, paymentsService, deadNationClient).Run(ctx)
	if err != nil {
		panic(err)
	}
}
