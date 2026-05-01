package main

import (
	"errors"
	"fmt"
)

type StockError struct {
	SKU       string
	Available int
	Requested int
}

func (e StockError) Error() string {
	return fmt.Sprintf("sku=%s available=%d requested=%d", e.SKU, e.Available, e.Requested)
}

func reserveStock(sku string, available int, requested int) error {
	if requested > available {
		return StockError{SKU: sku, Available: available, Requested: requested}
	}
	return nil
}

func placeOrder() error {
	if err := reserveStock("sku-9", 2, 4); err != nil {
		return fmt.Errorf("place order: %w", err)
	}
	return nil
}

func main() {
	if err := placeOrder(); err != nil {
		var stockErr StockError
		if errors.As(err, &stockErr) {
			fmt.Println("stock error:", stockErr)
		}
		fmt.Println("wrapped error:", err)
	}
}
