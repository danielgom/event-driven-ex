package outbox

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	watermillSQL "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/jmoiron/sqlx"
)

func NewPublisherForTx(ctx context.Context, tx *sqlx.Tx) (*forwarder.Publisher, error) {
	publisher, err := watermillSQL.NewPublisher(tx, watermillSQL.PublisherConfig{
		SchemaAdapter: watermillSQL.DefaultPostgreSQLSchema{},
	}, watermill.NewSlogLogger(log.FromContext(ctx)))
	if err != nil {
		return nil, fmt.Errorf("failed to create outbox tx publisher: %w", err)
	}

	decoratedPublisher := forwarder.NewPublisher(publisher, forwarder.PublisherConfig{ForwarderTopic: outboxTopic})

	return decoratedPublisher, nil
}
