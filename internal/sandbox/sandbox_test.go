package sandbox

import (
	"bytes"
	"testing"
)

func TestBoundedOutput(t *testing.T) {
	var buf boundedBuffer
	if _, err := buf.Write(bytes.Repeat([]byte{1}, 1<<20)); err != nil {
		t.Fatal(err)
	}
	if _, err := buf.Write([]byte("x")); err == nil {
		t.Error("expected overflow")
	}
}
func TestUnusedInstanceIsInert(t *testing.T) {
	a, b := New(), New()
	if a.Token == b.Token || len(a.Token) != 32 {
		t.Fatal("tokens")
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
}
