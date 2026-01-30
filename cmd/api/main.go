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
	"context"
	"log"
	"log/slog"
	"os"

	_ "github.com/jairoprogramador/goecommerce/docs" // genera Swagger con: swag init -g cmd/api/main.go
	"github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	"github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/idempotency"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/postgres"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	var productRepo product.ProductRepository
	var pedidoRepo pedido.PedidoRepository

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL != "" {
		ctx := context.Background()
		pool, err := postgres.OpenPool(ctx, dbURL)
		if err != nil {
			log.Fatalf("conectar a Postgres: %v", err)
		}
		defer pool.Close()
		if err := postgres.Migrate(ctx, pool); err != nil {
			log.Fatalf("migrar esquema: %v", err)
		}
		slog.Info("usando Postgres", "database_url", maskURL(dbURL))
		productRepo = postgres.NewProductRepository(pool)
		pedidoRepo = postgres.NewPedidoRepository(pool)
	} else {
		slog.Info("usando persistencia en memoria (DATABASE_URL no definida)")
		productRepo = memory.NewProductRepository()
		pedidoRepo = memory.NewPedidoRepository()
	}

	idempotencySvc := idempotency.NewService()
	productHandler := handlers.NewProductHandler(productRepo)
	orderHandler := handlers.NewPedidoHandler(pedidoRepo, productRepo, idempotencySvc)
	r := http.Router(productHandler, orderHandler, logger)
	slog.Info("API iniciada", "addr", ":8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func maskURL(s string) string {
	if len(s) < 20 {
		return "***"
	}
	return s[:20] + "***"
}
