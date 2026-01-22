package common

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"

	commonHTTP "github.com/ThreeDotsLabs/go-event-driven/v2/common/http"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/labstack/echo/v4"
	"golang.org/x/sync/errgroup"
)

func StartService(ctx context.Context, addHandlers func(echo *echo.Echo)) {
	log.Init(slog.LevelInfo)

	e := commonHTTP.NewEcho()

	e.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	addHandlers(e)

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	errgrp := errgroup.Group{}

	errgrp.Go(func() error {
		return e.Start(":8080")
	})

	if err := errgrp.Wait(); err != nil {
		panic(err)
	}
}

type PublisherDecorator struct {
	pub message.Publisher
}

func (p PublisherDecorator) Publish(topic string, messages ...*message.Message) error {
	for _, msg := range messages {
		log.FromContext(msg.Context()).With(
			"message_uuid", msg.UUID,
			"topic", topic,
			"name", msg.Metadata.Get("name"),
		).Info("Publishing message")
	}

	return p.pub.Publish(topic, messages...)
}

func (p PublisherDecorator) Close() error {
	return p.pub.Close()
}
