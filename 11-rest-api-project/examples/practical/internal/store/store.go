package store

import "sync"

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type ProductStore interface {
	List() []Product
	Create(product Product) Product
}

type MemoryProductStore struct {
	mu       sync.Mutex
	nextID   int
	products []Product
}

func NewMemoryProductStore() *MemoryProductStore {
	return &MemoryProductStore{
		nextID: 1,
		products: []Product{
			{ID: 1, Name: "Keyboard", Price: 99.99},
		},
	}
}

func (s *MemoryProductStore) List() []Product {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Product, len(s.products))
	copy(out, s.products)
	return out
}

func (s *MemoryProductStore) Create(product Product) Product {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	product.ID = s.nextID
	s.products = append(s.products, product)
	return product
}
