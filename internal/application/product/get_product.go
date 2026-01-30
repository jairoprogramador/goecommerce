package product

import (
	"github.com/jairoprogramador/goecommerce/internal/domain/product"

	"github.com/google/uuid"
)

func GetProduct(repo product.ProductRepository, id uuid.UUID) (*product.Product, error) {
	return repo.FindByID(id)
}
