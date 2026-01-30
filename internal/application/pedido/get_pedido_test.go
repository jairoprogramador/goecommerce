package pedido

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func TestGetPedidoNotFound(t *testing.T) {
	repo := memory.NewPedidoRepository()
	_, err := GetPedido(repo, uuid.New())
	if err == nil {
		t.Fatal("esperado error pedido no encontrado")
	}
	if !errors.Is(err, pedido.ErrPedidoNoEncontrado) {
		t.Errorf("err = %v, want ErrPedidoNoEncontrado", err)
	}
}

func TestGetPedidoHappyPath(t *testing.T) {
	repo := memory.NewPedidoRepository()
	productID := uuid.New()
	price := 100.0
	quantity := 1
	item, _ := pedido.NewItem(productID, quantity, price)
	pedidoNew, _ := pedido.NewPedido([]*pedido.Item{item})

	_ = repo.Save(pedidoNew)

	pedidoGot, err := GetPedido(repo, pedidoNew.GetID())
	if err != nil {
		t.Fatalf("GetPedido: err = %v", err)
	}
	total := price * float64(quantity)
	if pedidoGot.GetID() != pedidoNew.GetID() || pedidoGot.GetTotal() != total {
		t.Errorf("pedidoGot = %+v", pedidoGot)
	}
}
