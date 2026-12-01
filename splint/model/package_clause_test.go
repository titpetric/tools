package model_test

import (
	"testing"

	"github.com/titpetric/tools/splint/model"
)

// TestPackageTarget covers the name a directory makes a clause answer to, and
// every directory the rule leaves alone.
func TestPackageTarget(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		clause string
		test   bool
		target string
		ok     bool
	}{
		{name: "a moved directory", dir: "testcmd", clause: "test", target: "testcmd", ok: true},
		{name: "an external test package", dir: "testcmd", clause: "test_test", test: true, target: "testcmd_test", ok: true},
		{name: "the external half of a moved directory", dir: "testcmd", clause: "old_test", test: true, target: "testcmd_test", ok: true},
		{name: "a test file of the package itself", dir: "testcmd", clause: "testcmd", test: true},
		{name: "a clause that already matches", dir: "testcmd", clause: "testcmd"},
		{name: "a non-test file naming the external package", dir: "testcmd", clause: "old_test", target: "testcmd", ok: true},
		{name: "a command not in a directory named for it", dir: "run", clause: "main"},
		{name: "a directory named main", dir: "main", clause: "old", target: "main", ok: true},
		{name: "a directory with a hyphen", dir: "my-pkg", clause: "mypkg"},
		{name: "a directory with a dot", dir: "my.pkg", clause: "mypkg"},
		{name: "a directory Go ignores", dir: "_testdata", clause: "testdata"},
		{name: "a testdata directory", dir: "testdata", clause: "data"},
		{name: "a keyword", dir: "type", clause: "old"},
		{name: "a major version directory", dir: "v2", clause: "old"},
		{name: "a base name starting with a digit", dir: "2fast", clause: "fast"},
		{name: "no directory at all", dir: "", clause: "old"},
		{name: "no clause at all", dir: "testcmd", clause: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			target, ok := model.PackageTarget(test.dir, test.clause, test.test)
			if ok != test.ok || target != test.target {
				t.Errorf("PackageTarget(%q, %q, %v) = %q, %v, want %q, %v",
					test.dir, test.clause, test.test, target, ok, test.target, test.ok)
			}
		})
	}
}
