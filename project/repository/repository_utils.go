package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmoiron/sqlx"
)

func updateInTxPgx(
	ctx context.Context,
	dbb *pgxpool.Pool,
	iso pgx.TxIsoLevel,
	fn func(ctx context.Context, tx pgx.Tx) error,
) (err error) {
	txx, err := dbb.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: iso,
	})
	if err != nil {
		return fmt.Errorf("could not begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			if rollbackErr := txx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}

			return
		}

		err = txx.Commit(ctx)
	}()

	return fn(ctx, txx)
}

func updateInTx(
	ctx context.Context,
	dbb *sqlx.DB,
	isolation sql.IsolationLevel,
	fn func(ctx context.Context, tx *sqlx.Tx) error,
) (err error) {
	txx, err := dbb.BeginTxx(ctx, &sql.TxOptions{
		Isolation: isolation,
	})
	if err != nil {
		return fmt.Errorf("could not begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			if rollbackErr := txx.Rollback(); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}

			return
		}

		err = txx.Commit()
	}()

	return fn(ctx, txx)
}
