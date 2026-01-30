package product

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func TestUpdateProductHappyPath(t *testing.T) {
	repo := memory.NewProductRepository()

	name := "Laptop"
	price := 999.00
	stock := 10
	pLaptop, _ := product.NewProduct(name, price, stock)

	_ = repo.Save(pLaptop)
	pLaptopId := pLaptop.GetId()

	newName := "Laptop Pro"
	newPrice := 1299.00
	newStock := 5
	pLaptopUpdated, err := UpdateProduct(repo, pLaptopId, newName, newPrice, newStock)

	if err != nil {
		t.Fatalf("UpdateProduct: err = %v", err)
	}
	if pLaptopUpdated.GetName() != newName || pLaptopUpdated.GetPrice() != newPrice || pLaptopUpdated.GetStock() != newStock {
		t.Errorf("got name=%q price=%f stock=%d, want name=%q price=%f stock=%d",
			pLaptopUpdated.GetName(), pLaptopUpdated.GetPrice(), pLaptopUpdated.GetStock(), newName, newPrice, newStock)
	}

	persisted, _ := repo.FindByID(pLaptopId)
	if persisted.GetName() != newName || persisted.GetStock() != newStock {
		t.Errorf("persisted no refleja la actualización: %+v", persisted)
	}
}

func TestUpdateProductNotFound(t *testing.T) {
	repo := memory.NewProductRepository()
	id := uuid.New()
	name := "Laptop"
	price := 999.00
	stock := 10
	_, err := UpdateProduct(repo, id, name, price, stock)
	if err == nil {
		t.Fatal("esperado error producto no encontrado")
	}
	if !errors.Is(err, product.ErrProductoNoEncontrado) {
		t.Errorf("err = %v, want ErrProductoNoEncontrado", err)
	}
}
