package analyzer_test

import (
	"testing"

	"github.com/titpetric/tools/splint/parsers/analyzer"
)

func TestLoadModules(t *testing.T) {
	mods, err := analyzer.ListModules(".", "telemetry")
	if err != nil {
		t.Fatalf("ListModules returned error: %v", err)
	}

	if len(mods) == 0 {
		t.Log("no modules found")
		return
	}

	for _, m := range mods {
		t.Logf("module: %s", m)
	}
}
