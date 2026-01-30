package pedido

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func TestCreatePedidoHappyPath(t *testing.T) {
	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()

	productName := "Laptop"
	productPrice := 999.0
	productStock := 10
	productNew, _ := product.NewProduct(productName, productPrice, productStock)
	_ = productRepo.Save(productNew)
	productID := productNew.GetId()

	quantity := 2
	items := []PedidoItemInput{{ProductID: productID, Quantity: quantity}}

	pedidoNew, err := CreatePedido(pedidoRepo, productRepo, items)
	if err != nil {
		t.Fatalf("CreateOrder: err = %v", err)
	}
	total := productPrice * float64(quantity)
	if pedidoNew.GetTotal() != total {
		t.Errorf("total = %f, want %f", pedidoNew.GetTotal(), total)
	}
	productFound, _ := productRepo.FindByID(productID)
	stockAfter := productStock - quantity
	if productFound.GetStock() != stockAfter {
		t.Errorf("stock después del pedido = %d, want %d", productFound.GetStock(), stockAfter)
	}

	gotPedido, _ := pedidoRepo.FindByID(pedidoNew.GetID())
	if gotPedido.GetID() != pedidoNew.GetID() {
		t.Error("pedido no persistido correctamente")
	}
}

func TestCreatePedidoStockInsuficiente(t *testing.T) {
	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()

	productName := "Laptop"
	productPrice := 999.0
	productStock := 5
	productNew, _ := product.NewProduct(productName, productPrice, productStock)
	_ = productRepo.Save(productNew)

	quantity := 10
	items := []PedidoItemInput{{ProductID: productNew.GetId(), Quantity: quantity}}

	_, err := CreatePedido(pedidoRepo, productRepo, items)
	if err == nil {
		t.Fatal("esperado error stock insuficiente")
	}
	if !errors.Is(err, pedido.ErrStockInsuficiente) {
		t.Errorf("err = %v, want ErrStockInsuficiente", err)
	}

	gotProduct, _ := productRepo.FindByID(productNew.GetId())
	if gotProduct.GetStock() != productStock {
		t.Errorf("stock no debe cambiar: got %d", gotProduct.GetStock())
	}
}

func TestCreatePedidoProductoNoEncontrado(t *testing.T) {
	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()
	productID := uuid.New()

	items := []PedidoItemInput{{ProductID: productID, Quantity: 1}}
	_, err := CreatePedido(pedidoRepo, productRepo, items)

	if err == nil {
		t.Fatal("esperado error producto no encontrado")
	}
	if !errors.Is(err, product.ErrProductoNoEncontrado) {
		t.Errorf("err = %v, want ErrProductoNoEncontrado", err)
	}
}

func TestCreatePedidoItemsVacios(t *testing.T) {
	pedidoRepo := memory.NewPedidoRepository()
	productRepo := memory.NewProductRepository()

	_, err := CreatePedido(pedidoRepo, productRepo, nil)
	if err == nil {
		t.Fatal("esperado error ítems vacíos")
	}
	if !errors.Is(err, pedido.ErrItemsVacios) {
		t.Errorf("err = %v, want ErrItemsVacios", err)
	}
}
