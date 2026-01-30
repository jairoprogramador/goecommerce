package product

import (
	"errors"
	"testing"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func TestCreateProductHappyPath(t *testing.T) {
	repo := memory.NewProductRepository()
	name := "Laptop"
	price := 999.00
	stock := 10
	p, err := CreateProduct(repo, name, price, stock)
	if err != nil {
		t.Fatalf("CreateProduct: err = %v", err)
	}
	if p.GetName() != name || p.GetStock() != stock {
		t.Errorf("product = %+v", p)
	}
	got, err := repo.FindByID(p.GetId())
	if err != nil || got == nil {
		t.Fatalf("FindByID after create: err = %v", err)
	}
}

func TestCreateProductErrorDominio(t *testing.T) {
	repo := memory.NewProductRepository()
	name := "Laptop"
	price := 0.0
	stock := 10
	_, err := CreateProduct(repo, name, price, stock)
	if err == nil {
		t.Fatal("esperado error por precio inválido")
	}
	if !errors.Is(err, product.ErrPrecioInvalido) {
		t.Errorf("err = %v, want ErrPrecioInvalido", err)
	}
}
