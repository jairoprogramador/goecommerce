package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/middleware"
)

func Router(productHandler *handlers.ProductHandler, orderHandler *handlers.PedidoHandler, log *slog.Logger) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.Logger(log))
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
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
