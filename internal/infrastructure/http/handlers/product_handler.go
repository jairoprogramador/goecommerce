package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appproduct "github.com/jairoprogramador/goecommerce/internal/application/product"
	domproduct "github.com/jairoprogramador/goecommerce/internal/domain/product"
	"github.com/jairoprogramador/goecommerce/internal/infrastructure/http/errormap"
)

type ProductHandler struct {
	repo domproduct.ProductRepository
}

func NewProductHandler(repo domproduct.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

type CreateProductRequest struct {
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"required"`
	Stock int     `json:"stock" binding:"required"`
}

type UpdateProductRequest struct {
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"required"`
	Stock int     `json:"stock" binding:"required"`
}

type ProductResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Stock     int     `json:"stock"`
	CreatedAt string  `json:"created_at"`
}

func toResponse(p *domproduct.Product) ProductResponse {
	return ProductResponse{
		ID:        p.GetId().String(),
		Name:      p.GetName(),
		Price:     p.GetPrice(),
		Stock:     p.GetStock(),
		CreatedAt: p.GetCreatedAt().Format("2006-01-02T15:04:05Z07:00"),
	}
}

func validarInputProduct(name string, price float64, stock int) (ok bool, code int, msg string) {
	if name == "" {
		return false, http.StatusBadRequest, "name es requerido"
	}
	if price <= 0 {
		return false, http.StatusBadRequest, "price debe ser mayor a 0"
	}
	if stock < 0 {
		return false, http.StatusBadRequest, "stock debe ser mayor o igual a 0"
	}
	return true, 0, ""
}

// Create godoc
//
//	@Summary		Crear producto
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@Param			body	body		CreateProductRequest	true	"Datos del producto"
//	@Success		201		{object}	ProductResponse
//	@Failure		400		{object}	map[string]string	"Input inválido"
//	@Failure		422		{object}	map[string]string	"Regla de dominio violada"
//	@Router			/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input inválido: " + err.Error()})
		return
	}
	if ok, code, msg := validarInputProduct(req.Name, req.Price, req.Stock); !ok {
		c.JSON(code, gin.H{"error": msg})
		return
	}
	p, err := appproduct.CreateProduct(h.repo, req.Name, req.Price, req.Stock)
	if err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusCreated, toResponse(p))
}

// List godoc
//
//	@Summary		Listar productos
//	@Tags			products
//	@Produce		json
//	@Success		200	{array}		ProductResponse
//	@Router			/products [get]
func (h *ProductHandler) List(c *gin.Context) {
	list, err := appproduct.ListProducts(h.repo)
	if err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}
	out := make([]ProductResponse, len(list))
	for i, p := range list {
		out[i] = toResponse(p)
	}
	c.JSON(http.StatusOK, out)
}

// GetByID godoc
//
//	@Summary		Obtener producto por ID
//	@Tags			products
//	@Produce		json
//	@Param			id	path		string	true	"UUID del producto"
//	@Success		200	{object}	ProductResponse
//	@Failure		400	{object}	map[string]string	"ID inválido"
//	@Failure		404	{object}	map[string]string	"Producto no encontrado"
//	@Router			/products/{id} [get]
func (h *ProductHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	p, err := appproduct.GetProduct(h.repo, id)
	if err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, toResponse(p))
}

// Update godoc
//
//	@Summary		Actualizar producto
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"UUID del producto"
//	@Param			body	body		UpdateProductRequest	true	"Datos a actualizar"
//	@Success		200		{object}	ProductResponse
//	@Failure		400		{object}	map[string]string	"Input inválido"
//	@Failure		404		{object}	map[string]string	"Producto no encontrado"
//	@Failure		422		{object}	map[string]string	"Regla de dominio violada"
//	@Router			/products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input inválido: " + err.Error()})
		return
	}
	if ok, code, msg := validarInputProduct(req.Name, req.Price, req.Stock); !ok {
		c.JSON(code, gin.H{"error": msg})
		return
	}
	p, err := appproduct.UpdateProduct(h.repo, id, req.Name, req.Price, req.Stock)
	if err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, toResponse(p))
}

// Delete godoc
//
//	@Summary		Eliminar producto
//	@Tags			products
//	@Param			id	path		string	true	"UUID del producto"
//	@Success		204	"No content"
//	@Failure		400	{object}	map[string]string	"ID inválido"
//	@Failure		404	{object}	map[string]string	"Producto no encontrado"
//	@Router			/products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	if err := appproduct.DeleteProduct(h.repo, id); err != nil {
		code, msg := errormap.StatusFromError(err)
		c.JSON(code, gin.H{"error": msg})
		return
	}
	c.Status(http.StatusNoContent)
}
