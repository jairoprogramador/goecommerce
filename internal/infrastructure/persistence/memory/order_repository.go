package memory

import (
	"github.com/google/uuid"
	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"sync"
)

type PedidoRepository struct {
	mu   sync.RWMutex
	byID map[uuid.UUID]*pedido.Pedido
}

func NewPedidoRepository() *PedidoRepository {
	return &PedidoRepository{
		byID: make(map[uuid.UUID]*pedido.Pedido),
	}
}

func (r *PedidoRepository) Save(pedido *pedido.Pedido) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[pedido.GetID()] = pedido
	return nil
}

func (r *PedidoRepository) FindByID(id uuid.UUID) (*pedido.Pedido, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pedidoFound, ok := r.byID[id]
	if !ok || pedidoFound == nil {
		return nil, pedido.ErrPedidoNoEncontrado
	}
	return pedidoFound, nil
}
