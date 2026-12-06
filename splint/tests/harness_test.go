package tests_test

import (
	"os"
	"testing"
)

func harness(t *testing.T) {
	t.Helper()
	if os.Getenv("SPLINT_HARNESS") == "" {
		t.Skip("set SPLINT_HARNESS=1, or run atkins parity, bench or corpus")
	}
}
