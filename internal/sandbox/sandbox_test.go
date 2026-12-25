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
func TestLocalEndpoints(t *testing.T) {
	for _, address := range []string{"unix:///var/run/docker.sock", "npipe:////./pipe/dockerDesktopLinuxEngine"} {
		if !localEndpoint(address) {
			t.Errorf("rejected local address %q", address)
		}
	}
	for _, address := range []string{"tcp://localhost:2375", "ssh://remote", "npipe:////remote/pipe/docker", ""} {
		if localEndpoint(address) {
			t.Errorf("accepted remote or empty address %q", address)
		}
	}
}
