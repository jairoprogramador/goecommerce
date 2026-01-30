package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
)

type PedidoRepository struct {
	pool *pgxpool.Pool
}

func NewPedidoRepository(pool *pgxpool.Pool) *PedidoRepository {
	return &PedidoRepository{pool: pool}
}

func (r *PedidoRepository) Save(pedidoObject *pedido.Pedido) error {
	ctx := context.Background()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO orders (id, total, created_at) VALUES ($1, $2, $3)`,
		pedidoObject.GetID(), pedidoObject.GetTotal(), pedidoObject.GetCreatedAt(),
	)
	if err != nil {
		return err
	}

	for _, it := range pedidoObject.GetItems() {
		_, err = tx.Exec(ctx,
			`INSERT INTO order_items (order_id, product_id, quantity, unit_price)
			 VALUES ($1, $2, $3, $4)`,
			pedidoObject.GetID(), it.GetProductID(), it.GetQuantity(), it.GetUnitPrice(),
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PedidoRepository) FindByID(id uuid.UUID) (*pedido.Pedido, error) {
	ctx := context.Background()
	var total float64
	var createdAt time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT total, created_at FROM orders WHERE id = $1`, id,
	).Scan(&total, &createdAt)
	if err != nil {
		if isNoRows(err) {
			return nil, pedido.ErrPedidoNoEncontrado
		}
		return nil, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT product_id, quantity, unit_price FROM order_items WHERE order_id = $1 ORDER BY product_id`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*pedido.Item
	for rows.Next() {
		var productID uuid.UUID
		var quantity int
		var unitPrice float64
		if err := rows.Scan(&productID, &quantity, &unitPrice); err != nil {
			return nil, err
		}
		it, err := pedido.NewItem(productID, quantity, unitPrice)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pedido.HydratePedido(id, items, total, createdAt)
}
