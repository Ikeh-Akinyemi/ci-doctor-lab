package catalog

import (
	"encoding/json"
	"fmt"
	"os"
)

// Order is one line of order history.
type Order struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

// LoadOrders reads a JSON array of orders from path.
func LoadOrders(path string) ([]Order, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load orders: %w", err)
	}
	var orders []Order
	if err := json.Unmarshal(data, &orders); err != nil {
		return nil, fmt.Errorf("decode orders %s: %w", path, err)
	}
	return orders, nil
}

// UnitsSold totals the quantity ordered for each SKU.
func UnitsSold(orders []Order) map[string]int {
	sold := make(map[string]int)
	for _, o := range orders {
		sold[o.SKU] += o.Quantity
	}
	return sold
}
