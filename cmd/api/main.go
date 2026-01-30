// Package main API REST e-commerce (productos y pedidos).
//
//	@title			Go E-commerce API
//	@version		1.0
//	@description	API REST para productos y pedidos. Soporta Idempotency Key en POST /orders.
//	@host			localhost:8080
//	@BasePath		/
//	@schemes		http
package main

import (
	"log"
	"log/slog"
	"os"

	_ "github.com/jairoprogramador/goecommerce/docs" // genera Swagger con: swag init -g cmd/api/main.go
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/idempotency"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()
	idempotencySvc := idempotency.NewService()
	productHandler := handlers.NewProductHandler(productRepo)
	orderHandler := handlers.NewPedidoHandler(pedidoRepo, productRepo, idempotencySvc)
	r := http.Router(productHandler, orderHandler, logger)
	slog.Info("API iniciada", "addr", ":8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
