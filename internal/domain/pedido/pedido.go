package pedido

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrPedidoNoEncontrado = errors.New("pedido: pedido no encontrado")
	ErrStockInsuficiente  = errors.New("pedido: stock insuficiente para el producto")
	ErrItemsVacios        = errors.New("pedido: el pedido debe tener al menos un ítem")
	ErrCantidadInvalida   = errors.New("pedido: la cantidad debe ser mayor a 0")
)

type Pedido struct {
	id        uuid.UUID
	items     []*Item
	total     float64
	createdAt time.Time
}

func NewPedido(items []*Item) (*Pedido, error) {
	if len(items) == 0 {
		return nil, ErrItemsVacios
	}
	var total float64
	for _, it := range items {
		total += it.Subtotal()
	}
	now := time.Now().UTC()
	return &Pedido{
		id:        uuid.New(),
		items:     items,
		total:     total,
		createdAt: now,
	}, nil
}

func HydratePedido(id uuid.UUID, items []*Item, total float64, createdAt time.Time) (*Pedido, error) {
	if len(items) == 0 {
		return nil, ErrItemsVacios
	}
	return &Pedido{
		id:        id,
		items:     items,
		total:     total,
		createdAt: createdAt,
	}, nil
}

func (o *Pedido) GetID() uuid.UUID        { return o.id }
func (o *Pedido) GetItems() []*Item       { return o.items }
func (o *Pedido) GetTotal() float64       { return o.total }
func (o *Pedido) GetCreatedAt() time.Time { return o.createdAt }
