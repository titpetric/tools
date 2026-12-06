package tests_test

import (
	"os"
	"testing"
)

// harness skips a test that reads the workspace or the module cache.
// The black box unit tests run in every go test; the harness runs under
// SPLINT_HARNESS, which the atkins parity, bench and corpus tasks set.
func harness(t *testing.T) {
	t.Helper()
	if os.Getenv("SPLINT_HARNESS") == "" {
		t.Skip("set SPLINT_HARNESS=1, or run atkins parity, bench or corpus")
	}
}
