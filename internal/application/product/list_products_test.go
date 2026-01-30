package product

import (
	"testing"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func TestListProductsEmpty(t *testing.T) {
	repo := memory.NewProductRepository()
	list, err := ListProducts(repo)
	if err != nil {
		t.Fatalf("ListProducts: err = %v", err)
	}
	if list == nil {
		t.Fatal("lista no debe ser nil")
	}
	if len(list) != 0 {
		t.Errorf("len(list) = %d, want 0", len(list))
	}
}

func TestListProductsHappyPath(t *testing.T) {
	repo := memory.NewProductRepository()

	name1 := "Laptop"
	price1 := 999.00
	stock1 := 10
	p1, _ := product.NewProduct(name1, price1, stock1)

	name2 := "Mouse"
	price2 := 29.99
	stock2 := 50
	p2, _ := product.NewProduct(name2, price2, stock2)

	_ = repo.Save(p1)
	_ = repo.Save(p2)

	list, err := ListProducts(repo)
	if err != nil {
		t.Fatalf("ListProducts: err = %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len(list) = %d, want 2", len(list))
	}

	ids := make(map[string]bool)
	for _, p := range list {
		ids[p.GetId().String()] = true
	}
	if !ids[p1.GetId().String()] || !ids[p2.GetId().String()] {
		t.Errorf("list no contiene los productos creados: %+v", list)
	}
}
