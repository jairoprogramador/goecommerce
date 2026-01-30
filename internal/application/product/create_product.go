package product

import (
	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

func CreateProduct(repo product.ProductRepository, name string, price float64, stock int) (*product.Product, error) {
	p, err := product.NewProduct(name, price, stock)
	if err != nil {
		return nil, err
	}
	if err := repo.Save(p); err != nil {
		return nil, err
	}
	return p, nil
}
