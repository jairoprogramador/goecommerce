package errormap

import (
	"errors"
	"net/http"

	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

func StatusFromError(err error) (code int, message string) {
	if err == nil {
		return http.StatusOK, ""
	}
	switch {
	case errors.Is(err, product.ErrProductoNoEncontrado),
		errors.Is(err, pedido.ErrPedidoNoEncontrado):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, pedido.ErrStockInsuficiente):
		return http.StatusConflict, err.Error()
	case errors.Is(err, product.ErrNombreVacio),
		errors.Is(err, product.ErrPrecioInvalido),
		errors.Is(err, product.ErrStockInvalido),
		errors.Is(err, pedido.ErrItemsVacios),
		errors.Is(err, pedido.ErrCantidadInvalida):
		return http.StatusUnprocessableEntity, err.Error()
	default:
		return http.StatusInternalServerError, "error interno"
	}
}
