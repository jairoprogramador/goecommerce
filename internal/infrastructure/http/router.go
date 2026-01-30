package http

import (
	"github.com/gin-gonic/gin"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
)

func Router(productHandler *handlers.ProductHandler, orderHandler *handlers.PedidoHandler) *gin.Engine {
	r := gin.Default()
	products := r.Group("/products")
	{
		products.POST("", productHandler.Create)
		products.GET("", productHandler.List)
		products.GET("/:id", productHandler.GetByID)
		products.PUT("/:id", productHandler.Update)
		products.DELETE("/:id", productHandler.Delete)
	}
	orders := r.Group("/orders")
	{
		orders.POST("", orderHandler.Create)
		orders.GET("/:id", orderHandler.GetByID)
	}
	return r
}
