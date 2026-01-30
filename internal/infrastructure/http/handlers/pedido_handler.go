package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apppedido "github.com/jairoprogramador/goecommerce/internal/application/pedido"
	dompedido "github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	domproduct "github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/errormap"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/idempotency"
)

const IdempotencyKeyHeader = "Idempotency-Key"

type PedidoHandler struct {
	pedidoRepo     dompedido.PedidoRepository
	productRepo    domproduct.ProductRepository
	idempotencySvc *idempotency.Service
}

func NewPedidoHandler(
	pedidoRepo dompedido.PedidoRepository,
	productRepo domproduct.ProductRepository,
	idempotencySvc *idempotency.Service,
) *PedidoHandler {
	return &PedidoHandler{
		pedidoRepo:     pedidoRepo,
		productRepo:    productRepo,
		idempotencySvc: idempotencySvc,
	}
}

type CreatePedidoRequest struct {
	Items []PedidoItemRequest `json:"items" binding:"required"`
}

type PedidoItemRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required"`
}

type PedidoResponse struct {
	ID        string           `json:"id"`
	Items     []PedidoItemResp `json:"items"`
	Total     float64          `json:"total"`
	CreatedAt string           `json:"created_at"`
}

type PedidoItemResp struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
}

func pedidoToResponse(pedido *dompedido.Pedido) PedidoResponse {
	items := make([]PedidoItemResp, len(pedido.GetItems()))
	for i, it := range pedido.GetItems() {
		items[i] = PedidoItemResp{
			ProductID: it.GetProductID().String(),
			Quantity:  it.GetQuantity(),
			UnitPrice: it.GetUnitPrice(),
			Subtotal:  it.Subtotal(),
		}
	}
	return PedidoResponse{
		ID:        pedido.GetID().String(),
		Items:     items,
		Total:     pedido.GetTotal(),
		CreatedAt: pedido.GetCreatedAt().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// Create godoc
//
//	@Summary		Crear pedido
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Param			Idempotency-Key	header		string				false	"Clave única para evitar pedidos duplicados (reintentos)"
//	@Param			body			body		CreatePedidoRequest	true	"Items del pedido (product_id, quantity)"
//	@Success		201				{object}	PedidoResponse
//	@Failure		400				{object}	map[string]string	"Input inválido"
//	@Failure		404				{object}	map[string]string	"Producto no encontrado"
//	@Failure		409				{object}	map[string]string	"Stock insuficiente"
//	@Failure		422				{object}	map[string]string	"Regla de dominio violada"
//	@Router			/orders [post]
func (h *PedidoHandler) Create(c *gin.Context) {
	idempotencyKey := c.GetHeader(IdempotencyKeyHeader)
	if idempotencyKey != "" {
		if resp, exists := h.idempotencySvc.Get(idempotencyKey); exists {
			c.Data(resp.StatusCode, "application/json", resp.Body)
			return
		}
	}

	var req CreatePedidoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input inválido: " + err.Error()})
		return
	}
	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "items es requerido y no puede estar vacío"})
		return
	}
	inputs := make([]apppedido.PedidoItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		if it.Quantity <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "quantity debe ser mayor a 0"})
			return
		}
		id, err := uuid.Parse(it.ProductID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "product_id inválido: " + it.ProductID})
			return
		}
		inputs = append(inputs, apppedido.PedidoItemInput{ProductID: id, Quantity: it.Quantity})
	}
	pedido, err := apppedido.CreatePedido(h.pedidoRepo, h.productRepo, inputs)
	if err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}

	response := pedidoToResponse(pedido)
	responseBody, err := json.Marshal(response)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al serializar la respuesta"})
		return
	}

	if idempotencyKey != "" {
		h.idempotencySvc.Set(idempotencyKey, http.StatusCreated, responseBody)
	}

	c.JSON(http.StatusCreated, response)
}

// GetByID godoc
//
//	@Summary		Obtener pedido por ID
//	@Tags			orders
//	@Produce		json
//	@Param			id	path		string	true	"UUID del pedido"
//	@Success		200	{object}	PedidoResponse
//	@Failure		400	{object}	map[string]string	"ID inválido"
//	@Failure		404	{object}	map[string]string	"Pedido no encontrado"
//	@Router			/orders/{id} [get]
func (h *PedidoHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	pedido, err := apppedido.GetPedido(h.pedidoRepo, id)
	if err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, pedidoToResponse(pedido))
}
