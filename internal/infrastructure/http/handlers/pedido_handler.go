package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apppedido "github.com/jairoprogramador/goecommerce/internal/application/pedido"
	dompedido "github.com/jairoprogramador/goecommerce/internal/domain/pedido"
	domproduct "github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/errormap"
)

type PedidoHandler struct {
	pedidoRepo  dompedido.PedidoRepository
	productRepo domproduct.ProductRepository
}

func NewPedidoHandler(pedidoRepo dompedido.PedidoRepository, productRepo domproduct.ProductRepository) *PedidoHandler {
	return &PedidoHandler{pedidoRepo: pedidoRepo, productRepo: productRepo}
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

func (h *PedidoHandler) Create(c *gin.Context) {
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
	c.JSON(http.StatusCreated, pedidoToResponse(pedido))
}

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
