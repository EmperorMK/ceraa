package miniapp

import (
	"testing"
	"time"
)

// A hostname that is not in DNS yet is what a freshly minted quick tunnel
// looks like. The probe must spend its grace window retrying instead of
// calling the origin dead at once.
func TestProbeOriginGivesANameErrorAGraceWindow(t *testing.T) {
	start := time.Now()
	err := probeOriginWithin("http://no-such-host.invalid:1234", 300*time.Millisecond, 50*time.Millisecond)
	if err == nil {
		t.Fatal("probing an unresolvable origin succeeded")
	}
	if !isNameResolutionError(err) {
		t.Fatalf("want a name resolution error, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Fatalf("probe took %s; the grace window is not bounded", elapsed)
	}
}

// A host that resolves but refuses the connection is genuinely dead: it must
// not be granted the DNS grace window.
func TestProbeOriginDoesNotWaitForARefusedHost(t *testing.T) {
	start := time.Now()
	if err := probeOriginWithin("http://127.0.0.1:1", 30*time.Second, time.Second); err == nil {
		t.Fatal("probing a refused origin succeeded")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("probe took %s; a refused connection should not get the DNS grace", elapsed)
	}
}
