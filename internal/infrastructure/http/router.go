package http

import (
	"github.com/gin-gonic/gin"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
)

func Router(productHandler *handlers.ProductHandler) *gin.Engine {
	r := gin.Default()
	products := r.Group("/products")
	{
		products.POST("", productHandler.Create)
		products.GET("", productHandler.List)
		products.GET("/:id", productHandler.GetByID)
		products.PUT("/:id", productHandler.Update)
		products.DELETE("/:id", productHandler.Delete)
	}
	return r
}
