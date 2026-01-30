package product

import (
	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

func UpdateProduct(repo product.ProductRepository, id uuid.UUID, name string, price float64, stock int) (*product.Product, error) {
	p, err := repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, product.ErrProductoNoEncontrado
	}
	if err := p.SetName(name); err != nil {
		return nil, err
	}
	if err := p.SetPrice(price); err != nil {
		return nil, err
	}
	if err := p.SetStock(stock); err != nil {
		return nil, err
	}
	if err := repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}
