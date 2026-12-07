package main

// tableMap maps physical tables to generated model names. Add one entry per table.
var tableMap = map[string]string{
	"order_items": "OrderItem",
	"orders":      "Order",
	"products":    "Product",
}
