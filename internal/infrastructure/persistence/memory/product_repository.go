package memory

import (
	"sync"

	"github.com/jairoprogramador/goecommerce/internal/domain/product"

	"github.com/google/uuid"
)

type ProductRepository struct {
	mu   sync.RWMutex
	byID map[uuid.UUID]*product.Product
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		byID: make(map[uuid.UUID]*product.Product),
	}
}

func (r *ProductRepository) Save(p *product.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[p.GetId()] = p
	return nil
}

func (r *ProductRepository) FindByID(id uuid.UUID) (*product.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byID[id]
	if !ok || p == nil {
		return nil, product.ErrProductoNoEncontrado
	}
	return p, nil
}

func (r *ProductRepository) FindAll() ([]*product.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*product.Product, 0, len(r.byID))
	for _, p := range r.byID {
		out = append(out, p)
	}
	return out, nil
}

func (r *ProductRepository) Update(p *product.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := p.GetId()
	if _, ok := r.byID[id]; !ok {
		return product.ErrProductoNoEncontrado
	}
	r.byID[id] = p
	return nil
}

func (r *ProductRepository) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[id]; !ok {
		return product.ErrProductoNoEncontrado
	}
	delete(r.byID, id)
	return nil
}
