package catalog

type Store interface {
	FindBySKU(sku string) (Product, bool)
}

type memoryStore struct {
	products map[string]Product
}

func NewMemoryStore() Store {
	return memoryStore{
		products: map[string]Product{
			"sku-1": {SKU: "sku-1", Name: "Dock", Price: 79.99},
		},
	}
}

func (s memoryStore) FindBySKU(sku string) (Product, bool) {
	product, ok := s.products[sku]
	return product, ok
}
