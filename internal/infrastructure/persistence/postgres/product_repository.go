package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Save(p *product.Product) error {
	_, err := r.pool.Exec(context.Background(),
		`INSERT INTO products (id, name, price, stock, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		p.GetId(), p.GetName(), p.GetPrice(), p.GetStock(), p.GetCreatedAt(),
	)
	return err
}

func (r *ProductRepository) FindByID(id uuid.UUID) (*product.Product, error) {
	var name string
	var price float64
	var stock int
	var createdAt time.Time
	err := r.pool.QueryRow(context.Background(),
		`SELECT name, price, stock, created_at FROM products WHERE id = $1`,
		id,
	).Scan(&name, &price, &stock, &createdAt)
	if err != nil {
		if isNoRows(err) {
			return nil, product.ErrProductoNoEncontrado
		}
		return nil, err
	}
	return product.HydrateProduct(id, name, price, stock, createdAt)
}

func (r *ProductRepository) FindAll() ([]*product.Product, error) {
	rows, err := r.pool.Query(context.Background(),
		`SELECT id, name, price, stock, created_at FROM products ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*product.Product
	for rows.Next() {
		var id uuid.UUID
		var name string
		var price float64
		var stock int
		var createdAt time.Time
		if err := rows.Scan(&id, &name, &price, &stock, &createdAt); err != nil {
			return nil, err
		}
		p, err := product.HydrateProduct(id, name, price, stock, createdAt)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *ProductRepository) Update(p *product.Product) error {
	cmd, err := r.pool.Exec(context.Background(),
		`UPDATE products SET name = $2, price = $3, stock = $4 WHERE id = $1`,
		p.GetId(), p.GetName(), p.GetPrice(), p.GetStock(),
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return product.ErrProductoNoEncontrado
	}
	return nil
}

func (r *ProductRepository) Delete(id uuid.UUID) error {
	cmd, err := r.pool.Exec(context.Background(), `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return product.ErrProductoNoEncontrado
	}
	return nil
}
