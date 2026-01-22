package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"golang.org/x/sync/errgroup"
	stdHTTP "net/http"
	"os"
	"os/signal"
	ticketsHttp "tickets/http"
	mess "tickets/message"
	"tickets/message/command"
	"tickets/message/event"
	"tickets/message/event/outbox"
	"tickets/read_model"
	"tickets/repository"
)

type Service struct {
	echoRouter           *echo.Echo
	messageHandlerRouter *message.Router
}

type ReceiptsService interface {
	event.ReceiptsService
	command.ReceiptsService
}

func New(
	dbPool *pgxpool.Pool,
	sqlxPool *sqlx.DB,
	fileAPI event.FileApi,
	spreadSheetsApi event.SpreadsheetsAPI,
	receiptsService ReceiptsService,
	paymentsService command.PaymentsService,
	deadNationClient event.DeadNationClient,
) Service {
	logger := watermill.NewSlogLogger(log.FromContext(context.Background()))

	rdb := mess.NewRedisClient()

	publisher := mess.NewRedisPublisher(rdb, logger)

	eventBus := event.NewEventBus(publisher)
	commandBus := command.NewCommandBus(publisher)

	ticketRepository := repository.NewTicketRepository(dbPool)
	showRepository := repository.NewShowRepository(dbPool)
	bookingRepository := repository.NewBookingRepository(dbPool, sqlxPool)
	eventDataLakeRepository := repository.NewEventDataLakeRepository(dbPool)

	readModel := read_model.NewOpsBookingReadModel(sqlxPool, eventBus)
	bundleRepository := read_model.NewVipBundleRepository(sqlxPool)

	eventHandler := event.NewMessageHandler(eventBus, ticketRepository, showRepository, spreadSheetsApi, fileAPI, receiptsService, deadNationClient, eventDataLakeRepository)

	commandHandler := command.NewCommandHandler(eventBus, receiptsService, paymentsService)

	router := mess.NewMessageHandlerRouter(eventHandler, commandHandler, rdb, readModel, logger)

	postgresSubscriber := outbox.NewPostgresSubscriber(sqlxPool, logger)

	outbox.AddForwarderHandler(postgresSubscriber, publisher, router, logger)

	echoRouter := ticketsHttp.NewHttpRouter(eventBus, commandBus, ticketRepository, showRepository, bookingRepository, readModel, bundleRepository)

	return Service{
		echoRouter:           echoRouter,
		messageHandlerRouter: router,
	}
}

func (s Service) Run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		err := s.messageHandlerRouter.Run(ctx)
		if err != nil {
			return fmt.Errorf("failed to run message handler router: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		<-s.messageHandlerRouter.Running()

		err := s.echoRouter.Start(":8080")
		if err != nil && !errors.Is(err, stdHTTP.ErrServerClosed) {
			return fmt.Errorf("failed to start echo router: %w", err)
		}

		return nil
	})

	g.Go(func() error {
		<-ctx.Done()
		return s.echoRouter.Shutdown(ctx)
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("failed to run service: %w", err)
	}

	return nil
}
