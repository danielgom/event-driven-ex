package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"log"
	"os"
)

func NewDbConnectionPool(ctx context.Context) (*pgxpool.Pool, error) {
	connPool, err := pgxpool.New(ctx, os.Getenv("POSTGRES_URL"))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	err = PingDB(ctx, connPool)
	if err != nil {
		log.Panicln("could not connect to database,", err.Error())
	}

	err = createInitTables(ctx, connPool)
	if err != nil {
		log.Panicln("could not create initial tables,", err.Error())
	}

	return connPool, nil
}

func NewSQLXConnectionPool(ctx context.Context) (*sqlx.DB, error) {
	connect, err := sqlx.ConnectContext(ctx, "postgres", os.Getenv("POSTGRES_URL"))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	return connect, nil
}

func createInitTables(ctx context.Context, conn *pgxpool.Pool) error {
	_, err := conn.Exec(ctx,
		`
				CREATE TABLE IF NOT EXISTS tickets
				(
				    ticket_id      UUID PRIMARY KEY,
				    price_amount   NUMERIC(10, 2) NOT NULL,
				    price_currency CHAR(3)        NOT NULL,
				    customer_email VARCHAR(255)   NOT NULL,
				    deleted_at     TIMESTAMP      NULL
				)
			`,
	)
	if err != nil {
		return fmt.Errorf("failed to create initial tickets table: %w", err)
	}

	_, err = conn.Exec(ctx,
		`
				CREATE TABLE IF NOT EXISTS shows
				(
				    show_id           UUID PRIMARY KEY,
				    dead_nation_id    UUID         NOT NULL,
				    number_of_tickets INT          NOT NULL,
				    start_time        TIMESTAMP    NOT NULL,
				    title             VARCHAR(255) NOT NULL,
				    venue             VARCHAR(255) NOT NULL,
				
				    UNIQUE (dead_nation_id)
				)
			`,
	)
	if err != nil {
		return fmt.Errorf("failed to create initial shows table: %w", err)
	}

	_, err = conn.Exec(ctx,
		`
				CREATE TABLE IF NOT EXISTS bookings
				(
				    booking_id        UUID PRIMARY KEY,
				    show_id           UUID         NOT NULL,
				    number_of_tickets INT          NOT NULL,
				    customer_email    VARCHAR(255) NOT NULL,
				    FOREIGN KEY (show_id) REFERENCES shows (show_id)
				)
			`,
	)
	if err != nil {
		return fmt.Errorf("failed to create initial bookings table: %w", err)
	}

	_, err = conn.Exec(ctx,
		`
			CREATE TABLE IF NOT EXISTS read_model_ops_bookings
			(
			    booking_id UUID PRIMARY KEY,
			    payload    JSONB NOT NULL
			);`,
	)
	if err != nil {
		return fmt.Errorf("failed to create initial read model ops bookings table: %w", err)
	}

	_, err = conn.Exec(ctx,
		`
			CREATE TABLE IF NOT EXISTS events
			(
			    event_id      UUID PRIMARY KEY,
			    published_at  TIMESTAMP    NOT NULL,
			    event_name    VARCHAR(255) NOT NULL,
			    event_payload JSONB        NOT NULL
			)`,
	)
	if err != nil {
		return fmt.Errorf("failed to create initial events table: %w", err)
	}

	_, err = conn.Exec(ctx,
		`
			CREATE TABLE IF NOT EXISTS vip_bundles (
				vip_bundle_id UUID PRIMARY KEY,
				booking_id UUID NOT NULL UNIQUE,
				payload JSONB NOT NULL
			) `,
	)
	if err != nil {
		return fmt.Errorf("failed to create initial vip bundles table: %w", err)
	}

	return nil
}

func PingDB(ctx context.Context, conn *pgxpool.Pool) error {
	err := conn.Ping(ctx)
	if err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}
