package main

import (
	"log"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/idempotency"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func main() {
	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()
	idempotencySvc := idempotency.NewService()
	productHandler := handlers.NewProductHandler(productRepo)
	orderHandler := handlers.NewPedidoHandler(pedidoRepo, productRepo, idempotencySvc)
	r := http.Router(productHandler, orderHandler)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
