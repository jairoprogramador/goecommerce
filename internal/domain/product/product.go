package product

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrPrecioInvalido       = errors.New("product: el precio debe ser mayor a 0")
	ErrStockInvalido        = errors.New("product: el stock debe ser mayor o igual a 0")
	ErrNombreVacio          = errors.New("product: el nombre no puede ser vacío")
	ErrProductoNoEncontrado = errors.New("product: producto no encontrado")
	ErrIDInvalido           = errors.New("product: id inválido")
	ErrCreatedAtInvalido    = errors.New("product: createdAt inválido")
)

type Product struct {
	id        uuid.UUID
	name      string
	price     float64
	stock     int
	createdAt time.Time
}

func NewProduct(name string, price float64, stock int) (*Product, error) {
	if name == "" {
		return nil, ErrNombreVacio
	}
	err := validatePrice(price)
	if err != nil {
		return nil, err
	}
	err = validateStock(stock)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return &Product{
		id:        uuid.New(),
		name:      name,
		price:     price,
		stock:     stock,
		createdAt: now,
	}, nil
}

func HydrateProduct(id uuid.UUID, name string, price float64, stock int, createdAt time.Time) (*Product, error) {
	if id == uuid.Nil {
		return nil, ErrIDInvalido
	}
	if createdAt.IsZero() {
		return nil, ErrCreatedAtInvalido
	}
	productNew, err := NewProduct(name, price, stock)
	if err != nil {
		return nil, err
	}
	return &Product{
		id:        id,
		name:      productNew.GetName(),
		price:     productNew.GetPrice(),
		stock:     productNew.GetStock(),
		createdAt: createdAt,
	}, nil
}

func (p *Product) SetName(name string) error {
	if name == "" {
		return ErrNombreVacio
	}
	p.name = name
	return nil
}

func (p *Product) SetPrice(price float64) error {
	err := validatePrice(price)
	if err != nil {
		return err
	}
	p.price = price
	return nil
}

func (p *Product) SetStock(stock int) error {
	err := validateStock(stock)
	if err != nil {
		return err
	}
	p.stock = stock
	return nil
}

func (p *Product) GetId() uuid.UUID {
	return p.id
}

func (p *Product) GetName() string {
	return p.name
}

func (p *Product) GetPrice() float64 {
	return p.price
}

func (p *Product) GetStock() int {
	return p.stock
}

func (p *Product) GetCreatedAt() time.Time {
	return p.createdAt
}

func validateStock(stock int) error {
	if stock < 0 {
		return ErrStockInvalido
	}
	return nil
}

func validatePrice(price float64) error {
	if price <= 0 {
		return ErrPrecioInvalido
	}
	return nil
}
