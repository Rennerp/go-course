package orders

import "fmt"

func Summary(orderID string, items int) string {
	return fmt.Sprintf("order=%s items=%d", orderID, items)
}
