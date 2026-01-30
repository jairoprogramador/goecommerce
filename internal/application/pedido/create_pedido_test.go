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
		t.Fatalf("CreatePedido: err = %v", err)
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

func TestCreatePedidoHappyPathMultiplesItems(t *testing.T) {
	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()

	productName1 := "Laptop"
	productPrice1 := 999.0
	productStock1 := 10
	productNew1, _ := product.NewProduct(productName1, productPrice1, productStock1)
	_ = productRepo.Save(productNew1)
	productID1 := productNew1.GetId()

	productName2 := "Mouse"
	productPrice2 := 29.99
	productStock2 := 50
	productNew2, _ := product.NewProduct(productName2, productPrice2, productStock2)
	_ = productRepo.Save(productNew2)
	productID2 := productNew2.GetId()

	quantity1 := 2
	quantity2 := 3
	items := []PedidoItemInput{
		{ProductID: productID1, Quantity: quantity1},
		{ProductID: productID2, Quantity: quantity2},
	}

	pedidoNew, err := CreatePedido(pedidoRepo, productRepo, items)
	if err != nil {
		t.Fatalf("CreatePedido: err = %v", err)
	}

	wantTotal := productPrice1*float64(quantity1) + productPrice2*float64(quantity2)
	if pedidoNew.GetTotal() != wantTotal {
		t.Errorf("total = %f, want %f", pedidoNew.GetTotal(), wantTotal)
	}
	if len(pedidoNew.GetItems()) != 2 {
		t.Errorf("len(items) = %d, want 2", len(pedidoNew.GetItems()))
	}

	gotP1, _ := productRepo.FindByID(productID1)
	gotP2, _ := productRepo.FindByID(productID2)
	if gotP1.GetStock() != 8 {
		t.Errorf("stock Laptop = %d, want 8", gotP1.GetStock())
	}
	if gotP2.GetStock() != 47 {
		t.Errorf("stock Mouse = %d, want 47", gotP2.GetStock())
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

func TestCreatePedidoItemsSliceVacio(t *testing.T) {
	pedidoRepo := memory.NewPedidoRepository()
	productRepo := memory.NewProductRepository()

	_, err := CreatePedido(pedidoRepo, productRepo, []PedidoItemInput{})
	if err == nil {
		t.Fatal("esperado error ítems vacíos")
	}
	if !errors.Is(err, pedido.ErrItemsVacios) {
		t.Errorf("err = %v, want ErrItemsVacios", err)
	}
}

func TestCreatePedidoCantidadInvalida(t *testing.T) {
	pedidoRepo := memory.NewPedidoRepository()
	productRepo := memory.NewProductRepository()
	p, _ := product.NewProduct("Laptop", 999, 10)
	_ = productRepo.Save(p)

	_, err := CreatePedido(pedidoRepo, productRepo, []PedidoItemInput{
		{ProductID: p.GetId(), Quantity: 0},
	})
	if err == nil {
		t.Fatal("esperado error cantidad inválida")
	}
	if !errors.Is(err, pedido.ErrCantidadInvalida) {
		t.Errorf("err = %v, want ErrCantidadInvalida", err)
	}

	_, err = CreatePedido(pedidoRepo, productRepo, []PedidoItemInput{
		{ProductID: p.GetId(), Quantity: -1},
	})
	if err == nil {
		t.Fatal("esperado error cantidad inválida (negativa)")
	}
	if !errors.Is(err, pedido.ErrCantidadInvalida) {
		t.Errorf("err = %v, want ErrCantidadInvalida", err)
	}
}
