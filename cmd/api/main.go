package main

import (
	"log"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func main() {
	productRepo := memory.NewProductRepository()
	orderRepo := memory.NewPedidoRepository()
	productHandler := handlers.NewProductHandler(productRepo)
	orderHandler := handlers.NewPedidoHandler(orderRepo, productRepo)
	r := http.Router(productHandler, orderHandler)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
