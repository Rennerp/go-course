package catalog

import "fmt"

type Service struct {
	store Store
}

func NewService(store Store) Service {
	return Service{store: store}
}

func (s Service) Summary(sku string) string {
	product, ok := s.store.FindBySKU(sku)
	if !ok {
		return "product not found"
	}

	return fmt.Sprintf("%s costs %.2f", product.Name, product.Price)
}
