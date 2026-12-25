package validation

import (
	"slices"
	"strings"
	"testing"

	"github.com/EnzoRetamiro/revault/internal/config"
)

func policy() config.Config {
	return config.Config{
		Schemas:   []string{"shop"},
		Tables:    []config.Table{{Name: "shop.order", MinRows: 10}},
		Relations: []config.Relation{{Child: "shop.order.buyer", Parent: "shop.customer.id"}},
		Checks:    []config.Check{{Name: "paid", SQL: "SELECT 'paid' = 'paid'"}},
	}
}

func TestScript(t *testing.T) {
	s := Script(policy())
	for _, want := range []string{
		"REPEATABLE READ READ ONLY", "SAVEPOINT probe;",
		`FROM "shop"."order"`, `WHERE p."id" = c."buyer"`,
		`c."buyer" IS NOT NULL`, "SELECT (SELECT ''paid'' = ''paid'') IS TRUE",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in script", want)
		}
	}
	for _, token := range []string{`\gexec`, `\set ON_ERROR_STOP on`, "ROLLBACK TO probe;"} {
		if strings.Count(s, token) != 5 {
			t.Errorf("expected %q for each check", token)
		}
	}
}

func TestParse(t *testing.T) {
	got, err := Parse(policy(), "t\r\nt\r\n10\r\n0\r\nt\r\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []Result{
		{"database", true, "true"},
		{"schema shop", true, "true"},
		{"table shop.order", true, "rows=10 minimum=10"},
		{"relation shop.order.buyer -> shop.customer.id", true, "orphans=0"},
		{"paid", true, "true"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCheckFailuresAreIndependent(t *testing.T) {
	for _, tc := range []struct{ table, reason string }{
		{"9", "rows=9 minimum=10"},
		{"error", "table missing or unreadable"},
		{"-1", "not an ordinary or partitioned table"},
	} {
		got, err := Parse(policy(), "t\nf\n"+tc.table+"\n3\nerror\n")
		if err != nil {
			t.Fatal(err)
		}
		if !got[0].Passed || got[1].Passed || got[2].Passed || got[3].Passed || got[4].Passed ||
			got[2].Detail != tc.reason || got[3].Detail != "orphans=3" || got[4].Detail != "query failed" {
			t.Errorf("unexpected failures: %+v", got)
		}
	}
}

func TestRejectMalformedOutputWithoutLeakingData(t *testing.T) {
	for _, output := range []string{
		"", "t\nt\n2\n0", "t\nt\n2\n0\nt\nt", "secret\nt\n2\n0\nt",
		"t\nt\nsecret\n0\nt", "t\nt\n2\n-1\nt", "t\nt\n2\n0\n\n",
	} {
		if got, err := Parse(policy(), output); got != nil || err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("expected a safe error, got %+v and %v", got, err)
		}
	}
}
