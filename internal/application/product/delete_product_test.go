package product

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func TestDeleteProductHappyPath(t *testing.T) {
	repo := memory.NewProductRepository()
	name := "Laptop"
	price := 999.00
	stock := 10
	p, _ := product.NewProduct(name, price, stock)
	_ = repo.Save(p)
	id := p.GetId()
	err := DeleteProduct(repo, id)
	if err != nil {
		t.Fatalf("DeleteProduct: err = %v", err)
	}
	_, err = repo.FindByID(id)
	if err == nil {
		t.Fatal("esperado error FindByID después de eliminar")
	}
	if !errors.Is(err, product.ErrProductoNoEncontrado) {
		t.Errorf("err = %v, want ErrProductoNoEncontrado", err)
	}
}

func TestDeleteProductNotFound(t *testing.T) {
	repo := memory.NewProductRepository()
	id := uuid.New()
	err := DeleteProduct(repo, id)
	if err == nil {
		t.Fatal("esperado error producto no encontrado")
	}
	if !errors.Is(err, product.ErrProductoNoEncontrado) {
		t.Errorf("err = %v, want ErrProductoNoEncontrado", err)
	}
}
