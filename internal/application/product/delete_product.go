package product

import (
	"github.com/jairoprogramador/goecommerce/internal/domain/product"

	"github.com/google/uuid"
)

func DeleteProduct(repo product.ProductRepository, id uuid.UUID) error {
	if _, err := repo.FindByID(id); err != nil {
		return err
	}
	return repo.Delete(id)
}
