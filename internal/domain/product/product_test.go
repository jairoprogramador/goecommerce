package product

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewProductHappyPath(t *testing.T) {
	name := "Laptop"
	price := 999.00
	stock := 10

	p, err := NewProduct(name, price, stock)
	if err != nil {
		t.Fatalf("New: err = %v", err)
	}
	if p.GetName() != name {
		t.Errorf("Name = %q, want Laptop", p.GetName())
	}
	if p.GetPrice() != price {
		t.Errorf("Price = %f, want %f", p.GetPrice(), price)
	}
	if p.GetStock() != stock {
		t.Errorf("Stock = %d, want 10", p.GetStock())
	}
	if p.GetId() == uuid.Nil {
		t.Error("ID no debe ser cero")
	}
	if p.GetCreatedAt().IsZero() {
		t.Error("CreatedAt no debe ser cero")
	}
}

func TestPrecioCero(t *testing.T) {
	_, err := NewProduct("Laptop", 0, 10)
	if err == nil {
		t.Fatal("esperado error por precio 0")
	}
	if !errors.Is(err, ErrPrecioInvalido) {
		t.Errorf("err = %v, want ErrPrecioInvalido", err)
	}
}

func TestPrecioNegativo(t *testing.T) {
	_, err := NewProduct("Laptop", -100, 10)
	if err == nil {
		t.Fatal("esperado error por precio <= 0")
	}
	if !errors.Is(err, ErrPrecioInvalido) {
		t.Errorf("err = %v, want ErrPrecioInvalido", err)
	}
}

func TestStockNegativo(t *testing.T) {
	_, err := NewProduct("Laptop", 99900, -1)
	if err == nil {
		t.Fatal("esperado error por stock negativo")
	}
	if !errors.Is(err, ErrStockInvalido) {
		t.Errorf("err = %v, want ErrStockInvalido", err)
	}
}

func TestUpdateStockHappyPath(t *testing.T) {
	p, _ := NewProduct("Laptop", 99900, 10)
	stock := 5
	err := p.SetStock(stock)
	if err != nil {
		t.Fatalf("SetStock: err = %v", err)
	}
	if p.GetStock() != stock {
		t.Errorf("Stock = %d, want %d", p.GetStock(), stock)
	}
}

func TestUpdateStockNegativo(t *testing.T) {
	p, _ := NewProduct("Laptop", 99900, 10)
	stock := -1
	err := p.SetStock(stock)
	if err == nil {
		t.Fatal("esperado error por stock negativo")
	}
	if !errors.Is(err, ErrStockInvalido) {
		t.Errorf("err = %v, want ErrStockInvalido", err)
	}
}

func TestUpdatePriceHappyPath(t *testing.T) {
	p, _ := NewProduct("Laptop", 99900, 10)
	price := 7990.00
	err := p.SetPrice(price)
	if err != nil {
		t.Fatalf("SetPrice: err = %v", err)
	}
	if p.GetPrice() != price {
		t.Errorf("Price = %f, want %f", p.GetPrice(), price)
	}
}

func TestUpdatePriceInvalido(t *testing.T) {
	p, _ := NewProduct("Laptop", 99900, 10)
	price := 0.00
	err := p.SetPrice(price)
	if err == nil {
		t.Fatal("esperado error por precio 0")
	}
	if !errors.Is(err, ErrPrecioInvalido) {
		t.Errorf("err = %v, want ErrPrecioInvalido", err)
	}
}
