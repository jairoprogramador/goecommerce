package pedido

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

type PedidoItemInput struct {
	ProductID uuid.UUID
	Quantity  int
}

type productPedido struct {
	item    *pedido.Item
	product *product.Product
}

func CreatePedido(
	pedidoRepo pedido.PedidoRepository,
	productRepo product.ProductRepository,
	items []PedidoItemInput,
) (*pedido.Pedido, error) {
	if len(items) == 0 {
		return nil, pedido.ErrItemsVacios
	}

	for _, it := range items {
		if it.Quantity <= 0 {
			return nil, pedido.ErrCantidadInvalida
		}
	}

	productsPedidos := make([]productPedido, len(items))
	g1, _ := errgroup.WithContext(context.Background())
	for itemIndex, itemProduct := range items {
		g1.Go(func() error {
			productFound, err := productRepo.FindByID(itemProduct.ProductID)
			if err != nil {
				return err
			}
			if productFound.GetStock() < itemProduct.Quantity {
				return pedido.ErrStockInsuficiente
			}
			itemNew, err := pedido.NewItem(itemProduct.ProductID, itemProduct.Quantity, productFound.GetPrice())
			if err != nil {
				return err
			}
			productsPedidos[itemIndex] = productPedido{item: itemNew, product: productFound}
			return nil
		})
	}
	if err := g1.Wait(); err != nil {
		return nil, err
	}

	pedidoItems := make([]*pedido.Item, len(productsPedidos))
	productsFound := make([]*product.Product, len(productsPedidos))
	for index, value := range productsPedidos {
		pedidoItems[index] = value.item
		productsFound[index] = value.product
	}

	pedidoNew, err := pedido.NewPedido(pedidoItems)
	if err != nil {
		return nil, err
	}

	g2, _ := errgroup.WithContext(context.Background())
	for productIndex, productFound := range productsFound {
		g2.Go(func() error {
			qty := pedidoItems[productIndex].GetQuantity()
			newStock := productFound.GetStock() - qty
			if err := productFound.SetStock(newStock); err != nil {
				return err
			}
			return productRepo.Update(productFound)
		})
	}
	if err := g2.Wait(); err != nil {
		if errRollback := rollbackConcurrent(productRepo, pedidoItems); errRollback != nil {
			return nil, fmt.Errorf("%w; rollback stock: %w", err, errRollback)
		}
		return nil, err
	}

	if err := pedidoRepo.Save(pedidoNew); err != nil {
		if errRollback := rollbackConcurrent(productRepo, pedidoItems); errRollback != nil {
			return nil, fmt.Errorf("%w; rollback stock: %w", err, errRollback)
		}
		return nil, err
	}

	return pedidoNew, nil
}

func rollbackConcurrent(productRepo product.ProductRepository, pedidoItems []*pedido.Item) error {
	g, _ := errgroup.WithContext(context.Background())
	for _, itemValue := range pedidoItems {
		g.Go(func() error {
			productFound, err := productRepo.FindByID(itemValue.GetProductID())
			if err != nil {
				return err
			}
			if err := productFound.SetStock(productFound.GetStock() + itemValue.GetQuantity()); err != nil {
				return err
			}
			return productRepo.Update(productFound)
		})
	}
	return g.Wait()
}
