package product

import "github.com/google/uuid"

type ProductRepository interface {
	Save(p *Product) error
	FindByID(id uuid.UUID) (*Product, error)
	FindAll() ([]*Product, error)
	Update(p *Product) error
	Delete(id uuid.UUID) error
}
