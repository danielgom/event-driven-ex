package orders

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/jmoiron/sqlx"

	"remove_sagas/common"
)

type ProductStock struct {
	ProductID string `db:"product_id" json:"product_id"`
	Quantity  int    `db:"quantity" json:"quantity"`
}

func updateProductStock(db *sqlx.DB, stock ProductStock) error {
	_, err := db.Exec(`
			INSERT INTO stock (product_id, quantity)
			VALUES ($1, $2)
			ON CONFLICT (product_id) DO UPDATE SET quantity = stock.quantity + $2
		`, stock.ProductID, stock.Quantity)
	if err != nil {
		return fmt.Errorf("failed to update product stock: %w", err)
	}
	return nil
}

func addOrder(ctx context.Context, db *sqlx.DB, order Order) error {
	err := common.UpdateInTx(
		ctx,
		db,
		sql.LevelSerializable,
		func(ctx context.Context, tx *sqlx.Tx) error {
			_, err := tx.ExecContext(ctx,
				"INSERT INTO orders (order_id, shipped, cancelled) VALUES ($1, $2, $3)",
				order.OrderID,
				false,
				false,
			)
			if err != nil {
				return fmt.Errorf("failed to insert order: %w", err)
			}

			for product, quantity := range order.Products {
				_, err := tx.ExecContext(ctx,
					"INSERT INTO order_products (order_id, product_id, quantity) VALUES ($1, $2, $3)",
					order.OrderID,
					product,
					quantity,
				)
				if err != nil {
					return fmt.Errorf("failed to insert order_products: %w", err)
				}

				var quantityInStock int
				err = tx.QueryRowContext(ctx,
					"SELECT quantity FROM stock WHERE product_id = $1",
					product).Scan(&quantityInStock)
				if err != nil {
					return fmt.Errorf("failed to get quantity in stock: %w", err)
				}

				if quantityInStock < quantity {
					_, err := tx.ExecContext(ctx,
						"UPDATE orders SET cancelled = true WHERE order_id = $1",
						order.OrderID)
					if err != nil {
						return fmt.Errorf("failed to update order on out of stock: %w", err)
					}

					return common.ErrProductOutOfStock
				}

				// Reduce stock
				_, err = tx.Exec(
					"UPDATE stock SET quantity = quantity - $1 WHERE product_id = $2",
					quantity,
					product,
				)
				if err != nil {
					return fmt.Errorf("failed to update stock: %w", err)
				}

				_, err = tx.ExecContext(ctx,
					"UPDATE orders SET shipped = true WHERE order_id = $1",
					order.OrderID)
				if err != nil {
					return fmt.Errorf("failed to update order on available quantity: %w", err)
				}
			}

			return nil
		},
	)
	if err != nil {
		return err
	}

	return nil
}
