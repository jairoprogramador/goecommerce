package pedido

import (
	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
)

func GetPedido(repo pedido.PedidoRepository, id uuid.UUID) (*pedido.Pedido, error) {
	return repo.FindByID(id)
}
