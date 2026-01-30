package pedido

import (
	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

type PedidoItemInput struct {
	ProductID uuid.UUID
	Quantity  int
}

func CreatePedido(
	pedidoRepo pedido.PedidoRepository,
	productRepo product.ProductRepository,
	items []PedidoItemInput,
) (*pedido.Pedido, error) {
	if len(items) == 0 {
		return nil, pedido.ErrItemsVacios
	}

	pedidoItems := make([]*pedido.Item, 0, len(items))
	productsByItem := make([]*product.Product, 0, len(items))

	for _, it := range items {
		if it.Quantity <= 0 {
			return nil, pedido.ErrCantidadInvalida
		}
		productFound, err := productRepo.FindByID(it.ProductID)
		if err != nil {
			return nil, err
		}
		if productFound.GetStock() < it.Quantity {
			return nil, pedido.ErrStockInsuficiente
		}
		itemNew, err := pedido.NewItem(it.ProductID, it.Quantity, productFound.GetPrice())
		if err != nil {
			return nil, err
		}
		pedidoItems = append(pedidoItems, itemNew)
		productsByItem = append(productsByItem, productFound)
	}

	pedidoNew, err := pedido.NewPedido(pedidoItems)
	if err != nil {
		return nil, err
	}

	for i, productFound := range productsByItem {
		newStock := productFound.GetStock() - pedidoItems[i].GetQuantity()
		err := productFound.SetStock(newStock)
		if err != nil {
			return nil, err
		}

		if err := productRepo.Update(productFound); err != nil {
			return nil, err
		}
	}

	if err := pedidoRepo.Save(pedidoNew); err != nil {
		for _, item := range pedidoItems {
			productFound, errFind := productRepo.FindByID(item.GetProductID())
			if errFind != nil {
				return nil, errFind
			}
			stockRestaurado := productFound.GetStock() + item.GetQuantity()
			if errSet := productFound.SetStock(stockRestaurado); errSet != nil {
				return nil, errSet
			}
			if errUpdate := productRepo.Update(productFound); errUpdate != nil {
				return nil, errUpdate
			}
		}
		return nil, err
	}

	return pedidoNew, nil
}
