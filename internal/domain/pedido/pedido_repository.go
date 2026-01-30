package pedido

import "github.com/google/uuid"

type PedidoRepository interface {
	Save(o *Pedido) error
	FindByID(id uuid.UUID) (*Pedido, error)
}
