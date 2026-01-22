package common

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

var ErrProductOutOfStock = errors.New("product out of stock")

func InitializeDatabaseSchema(db *sqlx.DB) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			order_id UUID PRIMARY KEY,
			shipped BOOLEAN NOT NULL,
			cancelled BOOLEAN NOT NULL
		);

		CREATE TABLE IF NOT EXISTS order_products (
			order_id UUID NOT NULL,
			product_id UUID NOT NULL,
			quantity INT NOT NULL,

		    PRIMARY KEY (order_id, product_id)
		);

		CREATE TABLE IF NOT EXISTS stock (
			product_id UUID PRIMARY KEY,
			quantity INT NOT NULL
		);
	`)
	if err != nil {
		panic(err)
	}
}

func UpdateInTx(
	ctx context.Context,
	db *sqlx.DB,
	isolation sql.IsolationLevel,
	fn func(ctx context.Context, tx *sqlx.Tx) error,
) (err error) {
	tx, err := db.BeginTxx(ctx, &sql.TxOptions{Isolation: isolation})
	if err != nil {
		return fmt.Errorf("could not begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			if errors.Is(err, ErrProductOutOfStock) {
				err = tx.Commit()
				return
			}

			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
			return
		}

		err = tx.Commit()
	}()

	return fn(ctx, tx)
}
