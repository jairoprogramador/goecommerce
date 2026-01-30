package main

import (
	"log"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/handlers"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func main() {
	repo := memory.NewProductRepository()
	productHandler := handlers.NewProductHandler(repo)
	r := http.Router(productHandler)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
