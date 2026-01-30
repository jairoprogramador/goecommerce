package pedido

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewPedidoHappyPath(t *testing.T) {
	productID1 := uuid.New()
	productID2 := uuid.New()
	unitPrice1 := 100.0
	unitPrice2 := 50.0
	quantity1 := 1
	quantity2 := 2
	item1, _ := NewItem(productID1, quantity1, unitPrice1)
	item2, _ := NewItem(productID2, quantity2, unitPrice2)

	items := []*Item{item1, item2}

	pedido, err := NewPedido(items)
	if err != nil {
		t.Fatalf("NewPedido: err = %v", err)
	}
	total := unitPrice1*float64(quantity1) + unitPrice2*float64(quantity2)
	if pedido.GetTotal() != total {
		t.Errorf("total = %f, want %f", pedido.GetTotal(), total)
	}
	if len(pedido.GetItems()) != len(items) {
		t.Errorf("len(items) = %d, want %d", len(pedido.GetItems()), len(items))
	}
	if pedido.GetID() == uuid.Nil {
		t.Error("ID no debe ser cero")
	}
}

func TestNewPedidoItemsVacios(t *testing.T) {
	_, err := NewPedido(nil)
	if err == nil {
		t.Fatal("esperado error por ítems vacíos")
	}
	if !errors.Is(err, ErrItemsVacios) {
		t.Errorf("err = %v, want ErrItemsVacios", err)
	}
	_, err = NewPedido([]*Item{})
	if err == nil {
		t.Fatal("esperado error por ítems vacíos")
	}
	if !errors.Is(err, ErrItemsVacios) {
		t.Errorf("err = %v, want ErrItemsVacios", err)
	}
}
