package pedido

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrPrecioItemInvalido   = errors.New("item: el precio debe ser mayor a 0")
	ErrCantidadItemInvalida = errors.New("item: la cantidad debe ser mayor a 0")
)

type Item struct {
	productID uuid.UUID
	quantity  int
	unitPrice float64
}

func NewItem(productID uuid.UUID, quantity int, unitPrice float64) (*Item, error) {
	if quantity <= 0 {
		return nil, ErrCantidadItemInvalida
	}
	if unitPrice < 0 {
		return nil, ErrPrecioItemInvalido
	}
	return &Item{
		productID: productID,
		quantity:  quantity,
		unitPrice: unitPrice,
	}, nil
}

func (i *Item) GetProductID() uuid.UUID { return i.productID }
func (i *Item) GetQuantity() int        { return i.quantity }
func (i *Item) GetUnitPrice() float64   { return i.unitPrice }
func (i *Item) Subtotal() float64       { return i.unitPrice * float64(i.quantity) }
