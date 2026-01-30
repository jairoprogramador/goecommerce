package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func setupHandler() *ProductHandler {
	repo := memory.NewProductRepository()
	return NewProductHandler(repo)
}

func TestCreate_HappyPath(t *testing.T) {
	h := setupHandler()
	body := CreateProductRequest{Name: "Laptop", Price: 999.00, Stock: 10}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	h.Create(ctx)
	if w.Code != http.StatusCreated {
		t.Errorf("Create: code = %d, want 201", w.Code)
	}
	var res ProductResponse
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Name != "Laptop" || res.Price != 999 || res.Stock != 10 {
		t.Errorf("response = %+v", res)
	}
	if res.ID == "" {
		t.Error("ID no debe estar vacío")
	}
}

func TestCreate_ValidacionFallida_CantidadNegativa(t *testing.T) {
	h := setupHandler()
	body := CreateProductRequest{Name: "Laptop", Price: 999.00, Stock: -1}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	h.Create(ctx)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create con stock negativo: code = %d, want 400", w.Code)
	}
}

func TestCreate_ValidacionFallida_NombreVacio(t *testing.T) {
	h := setupHandler()
	body := CreateProductRequest{Name: "", Price: 999.00, Stock: 10}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	h.Create(ctx)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create con nombre vacío: code = %d, want 400", w.Code)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	h := setupHandler()
	req := httptest.NewRequest(http.MethodGet, "/products/550e8400-e29b-41d4-a716-446655440000", nil)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	ctx.Params = gin.Params{gin.Param{Key: "id", Value: "550e8400-e29b-41d4-a716-446655440000"}}
	h.GetByID(ctx)
	if w.Code != http.StatusNotFound {
		t.Errorf("GetByID inexistente: code = %d, want 404", w.Code)
	}
}

func TestDelete_NotFound(t *testing.T) {
	h := setupHandler()
	req := httptest.NewRequest(http.MethodDelete, "/products/550e8400-e29b-41d4-a716-446655440000", nil)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	ctx.Params = gin.Params{gin.Param{Key: "id", Value: "550e8400-e29b-41d4-a716-446655440000"}}
	h.Delete(ctx)
	if w.Code != http.StatusNotFound {
		t.Errorf("Delete inexistente: code = %d, want 404", w.Code)
	}
}
