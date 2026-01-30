package product

import (
	"errors"
	"testing"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"

	"github.com/google/uuid"
)

func TestGetProduct_NotFound(t *testing.T) {
	repo := memory.NewProductRepository()
	_, err := GetProduct(repo, uuid.New())
	if err == nil {
		t.Fatal("esperado error producto no encontrado")
	}
	if !errors.Is(err, product.ErrProductoNoEncontrado) {
		t.Errorf("err = %v, want ErrProductoNoEncontrado", err)
	}
}

func TestGetProductHappyPath(t *testing.T) {
	repo := memory.NewProductRepository()
	name := "Laptop"
	price := 999.00
	stock := 10
	p, _ := product.NewProduct(name, price, stock)
	_ = repo.Save(p)
	got, err := GetProduct(repo, p.GetId())
	if err != nil {
		t.Fatalf("GetProduct: err = %v", err)
	}
	if got.GetId() != p.GetId() || got.GetName() != "Laptop" {
		t.Errorf("got = %+v", got)
	}
}
