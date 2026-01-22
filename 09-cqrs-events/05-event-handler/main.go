package main

import (
	"context"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
)

type FollowRequestSent struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type EventsCounter interface {
	CountEvent() error
}

type EventsHandler struct {
	counter EventsCounter
}

func (e *EventsHandler) Handle(_ context.Context, _ *FollowRequestSent) error {
	return e.counter.CountEvent()
}

func NewFollowRequestSentHandler(counter EventsCounter) cqrs.EventHandler {
	e := EventsHandler{counter: counter}

	return cqrs.NewEventHandler("EventCounterHandler", e.Handle)
}
