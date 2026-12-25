//go:build integration

package sandbox

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	s := New()
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := s.Start(ctx, false); err != nil {
		t.Fatal(err)
	}
	// Even a matching label must not authorize deletion of another ID.
	mismatch := *s
	mismatch.id = strings.Repeat("0", 64)
	if err := mismatch.Close(); err != ErrCleanup {
		t.Fatalf("mismatched ownership: %v", err)
	}
	var out bytes.Buffer
	if err := command(ctx, nil, &out, "inspect", "--format", "{{.HostConfig.NetworkMode}} {{.HostConfig.ReadonlyRootfs}} {{len .HostConfig.PortBindings}} {{.Config.User}} {{range .Mounts}}{{.Type}} {{end}}", s.id); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "none true 0 postgres ") || strings.Contains(out.String(), "volume") || strings.Contains(out.String(), "bind") {
		t.Fatalf("isolation: %q", out.String())
	}
	if err := s.Seed(ctx, "CREATE TABLE public.probe(id integer); INSERT INTO public.probe VALUES(1);"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Validate(ctx, "SELECT current_user, current_setting('transaction_read_only'), count(*) FROM public.probe;")
	if err != nil || strings.TrimSpace(got) != "rv_reader|on|1" {
		t.Fatalf("reader %q %v", got, err)
	}
	for _, sql := range []string{"DELETE FROM public.probe;", "SET default_transaction_read_only=off; DELETE FROM public.probe;", "SET ROLE rv_loader;", "CREATE TEMP TABLE bad (i int);"} {
		if _, err := s.Validate(ctx, sql); err == nil {
			t.Errorf("reader executed %s", sql)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := command(ctx, nil, nil, "container", "inspect", s.id); err == nil {
		t.Error("owned container leaked")
	}
}

func TestAmbiguousCreateFailsClosed(t *testing.T) {
	s := New()
	var endpoint bytes.Buffer
	if err := command(t.Context(), nil, &endpoint, "context", "inspect", "--format", "{{.Endpoints.docker.Host}}"); err != nil {
		t.Fatal(err)
	}
	s.endpoint = strings.TrimSpace(endpoint.String())
	if !localEndpoint(s.endpoint) {
		t.Fatal("local Docker required")
	}
	s.attempted = true
	s.uncertain = true
	if err := s.Close(); err != ErrCleanup {
		t.Fatalf("ambiguous create: %v", err)
	}
}
