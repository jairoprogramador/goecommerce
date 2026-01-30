package product

import "github.com/jairoprogramador/goecommerce/internal/domain/product"

func ListProducts(repo product.ProductRepository) ([]*product.Product, error) {
	return repo.FindAll()
}
