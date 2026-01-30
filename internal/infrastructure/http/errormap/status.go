package errormap

import (
	"errors"
	"net/http"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"
)

func StatusFromError(err error) (code int, message string) {
	if err == nil {
		return http.StatusOK, ""
	}
	switch {
	case errors.Is(err, product.ErrProductoNoEncontrado):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, product.ErrNombreVacio),
		errors.Is(err, product.ErrPrecioInvalido),
		errors.Is(err, product.ErrStockInvalido):
		return http.StatusUnprocessableEntity, err.Error()
	default:
		return http.StatusInternalServerError, "error interno"
	}
}
