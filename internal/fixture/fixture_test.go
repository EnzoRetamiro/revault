package fixture

import (
	"strings"
	"testing"
)

func TestConfigRowCounts(t *testing.T) {
	for _, tc := range []struct {
		orders                     int
		customers, products, items int64
	}{
		{1, 1, 3, 1},
		{2, 1, 3, 3},
		{3, 1, 3, 6},
		{4, 1, 3, 7},
		{5, 2, 3, 9},
		{61, 16, 4, 121},
		{MaxOrders, 250_000, 50_000, 1_999_999},
	} {
		cfg := Config(tc.orders)
		if cfg.Backup.Path != "" || !cfg.Backup.CapturedAt.IsZero() {
			t.Fatal("fixture config should leave the backup unset")
		}
		cfg.Backup.Path = "shop.dump"
		if err := cfg.Validate(); err != nil {
			t.Fatalf("%d orders: invalid config: %v", tc.orders, err)
		}
		want := map[string]int64{
			"shop.customers":   tc.customers,
			"shop.products":    tc.products,
			"shop.inventory":   tc.products,
			"shop.orders":      int64(tc.orders),
			"shop.order_items": tc.items,
			"shop.payments":    int64(tc.orders),
		}
		for _, table := range cfg.Tables {
			if minRows, ok := want[table.Name]; !ok || table.MinRows != minRows {
				t.Errorf("%d orders: unexpected table check %+v", tc.orders, table)
			}
			delete(want, table.Name)
		}
		if len(want) != 0 {
			t.Errorf("%d orders: missing table checks %v", tc.orders, want)
		}
	}
}

func TestSQLRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		orders   int
		scenario string
	}{
		{-1, "healthy"},
		{0, "healthy"},
		{MaxOrders + 1, "healthy"},
		{1, ""},
		{1, "unknown"},
	} {
		if sql, err := SQL(tc.orders, tc.scenario); err == nil || sql != "" {
			t.Errorf("expected no script and an error for %+v", tc)
		}
	}
}

func TestSQLDeterministicAndSetBased(t *testing.T) {
	for _, n := range []int{1, MaxOrders} {
		healthy, err := SQL(n, "healthy")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(healthy, "{{") || !strings.Contains(healthy, "generate_series") {
			t.Fatalf("%d orders: incomplete script", n)
		}
		if len(healthy) > 16*1024 {
			t.Fatalf("%d orders: expected a small set-based script, got %d bytes", n, len(healthy))
		}
		for _, scenario := range []string{"healthy", "corrupt", "stale", "slow", "interrupted", "unavailable"} {
			got, err := SQL(n, scenario)
			if err != nil || got != healthy {
				t.Errorf("%s unexpectedly changed the source dataset: %v", scenario, err)
			}
		}
	}
}

func TestSQLFaultsAreDistinct(t *testing.T) {
	healthy, err := SQL(1, "healthy")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{healthy: "healthy"}
	for _, scenario := range []string{"missing-table", "missing-items", "wrong-totals", "payment-mismatch", "orphan"} {
		got, err := SQL(1, scenario)
		if err != nil {
			t.Fatal(err)
		}
		if duplicate, ok := seen[got]; ok {
			t.Errorf("%s and %s generated the same source", duplicate, scenario)
		}
		seen[got] = scenario
	}
}
