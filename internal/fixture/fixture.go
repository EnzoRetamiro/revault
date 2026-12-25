// Package fixture builds deterministic synthetic shop data and its recovery checks.
package fixture

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/EnzoRetamiro/revault/internal/config"
)

const MaxOrders = 1_000_000

//go:embed shop.sql
var shopSQL string

type sizes struct {
	customers, products, items int
}

func dataset(orders int) sizes {
	// Each group of three orders has one, two, then three line items.
	tail := orders % 3
	return sizes{
		customers: (orders + 3) / 4,
		products:  max(3, (orders+19)/20),
		items:     6*(orders/3) + tail*(tail+1)/2,
	}
}

// SQL returns a PostgreSQL seed script. Only validated integer sizes are
// interpolated. The scenario selects a fixed mutation before the dump.
func SQL(orders int, scenario string) (string, error) {
	if orders < 1 || orders > MaxOrders {
		return "", fmt.Errorf("orders must be between 1 and %d", MaxOrders)
	}
	var mutation string
	switch scenario {
	case "healthy", "corrupt", "stale", "slow", "interrupted", "unavailable":
		// The drill runner applies these conditions outside the source database.
	case "missing-table":
		mutation = "DROP TABLE shop.inventory;"
	case "missing-items":
		mutation = "DELETE FROM shop.order_items WHERE order_id = 1;"
	case "wrong-totals":
		// Keep the payment consistent so only the line-item reconciliation fails.
		mutation = `UPDATE shop.orders SET total_cents = total_cents + 1 WHERE id = 1;
UPDATE shop.payments SET amount_cents = amount_cents + 1 WHERE order_id = 1;`
	case "payment-mismatch":
		mutation = "UPDATE shop.payments SET amount_cents = amount_cents + 1 WHERE order_id = 1;"
	case "orphan":
		mutation = `ALTER TABLE shop.orders DROP CONSTRAINT orders_customer_fk;
UPDATE shop.orders SET customer_id = 0 WHERE id = 1;`
	default:
		return "", fmt.Errorf("unknown scenario %q", scenario)
	}

	s := dataset(orders)
	seed := strings.NewReplacer(
		"{{orders}}", strconv.Itoa(orders),
		"{{customers}}", strconv.Itoa(s.customers),
		"{{products}}", strconv.Itoa(s.products),
	).Replace(shopSQL)
	return seed + "\n" + mutation + "\n", nil
}

// Config describes the healthy dataset, independently of any injected fault.
// The caller supplies the path and capture time of the generated backup.
func Config(orders int) config.Config {
	s := dataset(orders)
	c := config.Defaults()
	c.Schemas = []string{"shop"}
	c.Tables = []config.Table{
		{Name: "shop.customers", MinRows: int64(s.customers)},
		{Name: "shop.products", MinRows: int64(s.products)},
		{Name: "shop.inventory", MinRows: int64(s.products)},
		{Name: "shop.orders", MinRows: int64(orders)},
		{Name: "shop.order_items", MinRows: int64(s.items)},
		{Name: "shop.payments", MinRows: int64(orders)},
	}
	c.Relations = []config.Relation{
		{Child: "shop.orders.customer_id", Parent: "shop.customers.id"},
		{Child: "shop.order_items.order_id", Parent: "shop.orders.id"},
		{Child: "shop.order_items.product_id", Parent: "shop.products.id"},
		{Child: "shop.payments.order_id", Parent: "shop.orders.id"},
		{Child: "shop.inventory.product_id", Parent: "shop.products.id"},
	}
	c.Checks = []config.Check{
		{Name: "orders_have_items", SQL: `SELECT NOT EXISTS (
    SELECT FROM shop.orders o
    WHERE NOT EXISTS (SELECT FROM shop.order_items i WHERE i.order_id = o.id)
)`},
		{Name: "order_totals_match", SQL: `SELECT NOT EXISTS (
    SELECT FROM shop.orders o
    JOIN (
        SELECT order_id, sum(quantity * unit_price_cents) AS subtotal
        FROM shop.order_items
        GROUP BY order_id
    ) i ON i.order_id = o.id
    WHERE o.total_cents IS DISTINCT FROM i.subtotal
)`},
		{Name: "payments_match", SQL: `SELECT NOT EXISTS (
    SELECT FROM shop.orders o
    LEFT JOIN shop.payments p ON p.order_id = o.id
    WHERE o.total_cents IS DISTINCT FROM p.amount_cents
)`},
	}
	return c
}
