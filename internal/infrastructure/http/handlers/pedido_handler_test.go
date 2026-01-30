package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	domproduct "github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/idempotency"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/persistence/memory"
)

func setupPedidoHandler(productPrice float64, productStock int) (*PedidoHandler, uuid.UUID) {
	productRepo := memory.NewProductRepository()
	pedidoRepo := memory.NewPedidoRepository()
	idempotencySvc := idempotency.NewService()
	productName := "Laptop"
	productNew, _ := domproduct.NewProduct(productName, productPrice, productStock)
	_ = productRepo.Save(productNew)
	return NewPedidoHandler(pedidoRepo, productRepo, idempotencySvc), productNew.GetId()
}

func TestCreatePedidoHappyPath(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, productID := setupPedidoHandler(productPrice, productStock)
	quantity := 2
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: productID.String(), Quantity: quantity},
		},
	}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusCreated {
		t.Errorf("Create: code = %d, want 201", recorder.Code)
	}
	var res PedidoResponse
	if err := json.NewDecoder(recorder.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.ID == "" {
		t.Error("ID no debe estar vacío")
	}
	if len(res.Items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(res.Items))
	}
	if res.Items[0].ProductID != productID.String() || res.Items[0].Quantity != quantity {
		t.Errorf("item = %+v", res.Items[0])
	}
	if res.Total != productPrice*float64(quantity) {
		t.Errorf("total = %f, want %f", res.Total, productPrice*float64(quantity))
	}
}

func TestCreatePedidoItemsVacios(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, _ := setupPedidoHandler(productPrice, productStock)
	body := CreatePedidoRequest{Items: []PedidoItemRequest{}}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Create con items vacíos: code = %d, want 400", recorder.Code)
	}
}

func TestCreatePedidoQuantityNegativa(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, productID := setupPedidoHandler(productPrice, productStock)
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: productID.String(), Quantity: 0},
		},
	}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Create con quantity 0: code = %d, want 400", recorder.Code)
	}
}

func TestCreatePedidoProductIDInvalido(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, _ := setupPedidoHandler(productPrice, productStock)
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: "no-es-uuid", Quantity: 1},
		},
	}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Create con product_id inválido: code = %d, want 400", recorder.Code)
	}
}

func TestCreatePedidoStockInsuficiente(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, productID := setupPedidoHandler(productPrice, productStock)
	quantity := 100
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: productID.String(), Quantity: quantity},
		},
	}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusConflict {
		t.Errorf("Create con stock insuficiente: code = %d, want 409", recorder.Code)
	}
}

func TestCreatePedidoProductoNoEncontrado(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, _ := setupPedidoHandler(productPrice, productStock)
	productID := uuid.New()
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: productID.String(), Quantity: 1},
		},
	}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusNotFound {
		t.Errorf("Create con producto inexistente: code = %d, want 404", recorder.Code)
	}
}

func TestGetPedidoByIDNotFound(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, _ := setupPedidoHandler(productPrice, productStock)
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/orders/"+id.String(), nil)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req
	ctx.Params = gin.Params{gin.Param{Key: "id", Value: id.String()}}

	handler.GetByID(ctx)
	if recorder.Code != http.StatusNotFound {
		t.Errorf("GetByID inexistente: code = %d, want 404", recorder.Code)
	}
}

func TestGetPedidoByIDHappyPath(t *testing.T) {
	productPrice := 999.0
	productStock := 10
	handler, productID := setupPedidoHandler(productPrice, productStock)
	quantity := 1
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: productID.String(), Quantity: quantity},
		},
	}
	bodyJSON, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = req

	handler.Create(ctx)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Create: code = %d, want 201", recorder.Code)
	}
	var createRes PedidoResponse
	_ = json.NewDecoder(recorder.Body).Decode(&createRes)
	pedidoID := createRes.ID

	reqGet := httptest.NewRequest(http.MethodGet, "/orders/"+pedidoID, nil)
	recGet := httptest.NewRecorder()
	ctxGet, _ := gin.CreateTestContext(recGet)
	ctxGet.Request = reqGet
	ctxGet.Params = gin.Params{gin.Param{Key: "id", Value: pedidoID}}

	handler.GetByID(ctxGet)
	if recGet.Code != http.StatusOK {
		t.Errorf("GetByID: code = %d, want 200", recGet.Code)
	}
	var getRes PedidoResponse
	if err := json.NewDecoder(recGet.Body).Decode(&getRes); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if getRes.ID != pedidoID || getRes.Total != productPrice*float64(quantity) {
		t.Errorf("response = %+v", getRes)
	}
}

func TestCreatePedido_IdempotencyKey(t *testing.T) {
	handler, productID := setupPedidoHandler(999, 10)
	idempotencyKey := "test-key-12345"
	body := CreatePedidoRequest{
		Items: []PedidoItemRequest{
			{ProductID: productID.String(), Quantity: 1},
		},
	}
	bodyJSON, _ := json.Marshal(body)

	// Primera petición: debe crear el pedido
	req1 := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Idempotency-Key", idempotencyKey)
	rec1 := httptest.NewRecorder()
	ctx1, _ := gin.CreateTestContext(rec1)
	ctx1.Request = req1
	handler.Create(ctx1)

	if rec1.Code != http.StatusCreated {
		t.Fatalf("Primera petición: code = %d, want 201", rec1.Code)
	}
	var res1 PedidoResponse
	if err := json.NewDecoder(rec1.Body).Decode(&res1); err != nil {
		t.Fatalf("decode primera respuesta: %v", err)
	}
	pedidoID1 := res1.ID

	// Segunda petición con la misma key: debe devolver la misma respuesta sin crear otro pedido
	req2 := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyJSON))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", idempotencyKey)
	rec2 := httptest.NewRecorder()
	ctx2, _ := gin.CreateTestContext(rec2)
	ctx2.Request = req2
	handler.Create(ctx2)

	if rec2.Code != http.StatusCreated {
		t.Errorf("Segunda petición: code = %d, want 201", rec2.Code)
	}
	var res2 PedidoResponse
	if err := json.NewDecoder(rec2.Body).Decode(&res2); err != nil {
		t.Fatalf("decode segunda respuesta: %v", err)
	}
	if res2.ID != pedidoID1 {
		t.Errorf("Segunda petición debe devolver el mismo pedido: ID1=%s, ID2=%s", pedidoID1, res2.ID)
	}
	if res2.Total != res1.Total {
		t.Errorf("Total debe ser igual: Total1=%f, Total2=%f", res1.Total, res2.Total)
	}
}
