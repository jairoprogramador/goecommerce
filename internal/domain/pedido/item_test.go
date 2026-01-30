package pedido

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewItemHappyPath(t *testing.T) {
	id := uuid.New()
	quantity := 2
	unitPrice := 99.50
	item, err := NewItem(id, quantity, unitPrice)
	if err != nil {
		t.Fatalf("NewItem: err = %v", err)
	}
	if item.GetProductID() != id || item.GetQuantity() != quantity || item.GetUnitPrice() != unitPrice {
		t.Errorf("item = %+v", item)
	}
	subtotal := unitPrice * float64(quantity)
	if item.Subtotal() != subtotal {
		t.Errorf("Subtotal = %f, want %f", item.Subtotal(), subtotal)
	}
}

func TestNewItemCantidadInvalida(t *testing.T) {
	productID := uuid.New()
	quantity := 0
	unitPrice := 10.0
	_, err := NewItem(productID, quantity, unitPrice)
	if err == nil {
		t.Fatal("esperado error por cantidad inválida")
	}
	if !errors.Is(err, ErrCantidadItemInvalida) {
		t.Errorf("err = %v, want ErrCantidadInvalida", err)
	}
}

func TestNewItemPrecioInvalido(t *testing.T) {
	productID := uuid.New()
	quantity := 1
	unitPrice := -10.0
	_, err := NewItem(productID, quantity, unitPrice)
	if err == nil {
		t.Fatal("esperado error por precio inválido")
	}
	if !errors.Is(err, ErrPrecioItemInvalido) {
		t.Errorf("err = %v, want ErrPrecioItemInvalido", err)
	}
}
