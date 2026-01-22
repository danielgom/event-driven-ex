package event

import (
	"context"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/dead_nation"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"tickets/entities"
)

type Handler struct {
	eventBus           *cqrs.EventBus
	ticketRepository   TicketRepository
	showRepository     ShowRepository
	spreadsheetsAPI    SpreadsheetsAPI
	fileApi            FileApi
	receiptsService    ReceiptsService
	deadNationClient   DeadNationClient
	RawEventRepository RawEventRepository
}

func NewMessageHandler(eventBus *cqrs.EventBus, ticketRepository TicketRepository,
	showRepository ShowRepository, spreadSheetsApi SpreadsheetsAPI, fileApi FileApi,
	receiptsService ReceiptsService, deadNationClient DeadNationClient, rawEventRepository RawEventRepository) *Handler {
	if eventBus == nil {
		panic("NewMessageHandler: eventBus is nil")
	}

	if ticketRepository == nil {
		panic("NewMessageHandler: ticketRepository is nil")
	}

	if showRepository == nil {
		panic("NewMessageHandler: showRepository is nil")
	}

	if spreadSheetsApi == nil {
		panic("NewMessageHandler: spreadSheetsApi is nil")
	}

	if receiptsService == nil {
		panic("NewMessageHandler: receiptsService is nil")
	}

	if deadNationClient == nil {
		panic("NewMessageHandler: deadNationClient is nil")
	}

	if rawEventRepository == nil {
		panic("NewMessageHandler: rawEventRepository is nil")
	}

	return &Handler{
		eventBus:           eventBus,
		ticketRepository:   ticketRepository,
		showRepository:     showRepository,
		spreadsheetsAPI:    spreadSheetsApi,
		fileApi:            fileApi,
		receiptsService:    receiptsService,
		deadNationClient:   deadNationClient,
		RawEventRepository: rawEventRepository,
	}
}

type DeadNationClient interface {
	PostTicketBookingWithResponse(ctx context.Context, request *dead_nation.PostTicketBookingRequest) error
}

type FileApi interface {
	UploadFile(ctx context.Context, fileID string, fileContent string) error
}

type SpreadsheetsAPI interface {
	AppendRow(ctx context.Context, sheetName string, row []string) error
}

type ReceiptsService interface {
	IssueReceipt(ctx context.Context, request *entities.IssueReceiptRequest) (*entities.IssueReceiptResponse, error)
}

type TicketRepository interface {
	StoreTicket(ctx context.Context, ticket *entities.Ticket) error
	DeleteTicket(ctx context.Context, ticketID string) error
}

type ShowRepository interface {
	ShowByID(ctx context.Context, showID string) (*entities.Show, error)
}

type RawEventRepository interface {
	StoreEvent(ctx context.Context, event *entities.RawEvent) error
}
