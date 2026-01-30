package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func setupHandler() *ProductHandler {
	repo := memory.NewProductRepository()
	return NewProductHandler(repo)
}

func TestCreateProductHappyPath(t *testing.T) {
	handler := setupHandler()
	name := "Laptop"
	price := 999.00
	stock := 10
	body := CreateProductRequest{Name: name, Price: price, Stock: stock}

	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusCreated {
		t.Errorf("Create: code = %d, want 201", recorder.Code)
	}
	var res ProductResponse
	if err := json.NewDecoder(recorder.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Name != name || res.Price != price || res.Stock != stock {
		t.Errorf("response = %+v", res)
	}
	if res.ID == "" {
		t.Error("ID no debe estar vacío")
	}
}

func TestCreateProductStockNegativa(t *testing.T) {
	handler := setupHandler()
	name := "Laptop"
	price := 999.00
	stock := -1
	body := CreateProductRequest{Name: name, Price: price, Stock: stock}

	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Create con stock negativo: code = %d, want 400", recorder.Code)
	}
}

func TestCreateProductNombreVacio(t *testing.T) {
	handler := setupHandler()
	name := ""
	price := 999.00
	stock := 10
	body := CreateProductRequest{Name: name, Price: price, Stock: stock}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Create con nombre vacío: code = %d, want 400", recorder.Code)
	}
}

func TestGetProductByIDNotFound(t *testing.T) {
	handler := setupHandler()
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/products/"+id.String(), nil)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req
	ctx.Params = gin.Params{gin.Param{Key: "id", Value: id.String()}}
	handler.GetByID(ctx)
	if recorder.Code != http.StatusNotFound {
		t.Errorf("GetByID inexistente: code = %d, want 404", recorder.Code)
	}
}

func TestDeleteProductNotFound(t *testing.T) {
	handler := setupHandler()
	id := uuid.New()
	req := httptest.NewRequest(http.MethodDelete, "/products/"+id.String(), nil)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req
	ctx.Params = gin.Params{gin.Param{Key: "id", Value: id.String()}}
	handler.Delete(ctx)
	if recorder.Code != http.StatusNotFound {
		t.Errorf("Delete inexistente: code = %d, want 404", recorder.Code)
	}
}
