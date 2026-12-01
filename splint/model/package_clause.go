package model

import (
	"go/token"
	"strings"
)

// PackageTarget returns the package name a directory's files should declare, and reports false for a main clause, a directory Go ignores or a base name Go rejects, a major-version directory such as v2, and a clause that already matches.
func PackageTarget(dir, clause string, test bool) (string, bool) {
	if clause == "" || clause == "main" || !packageDirName(dir) {
		return "", false
	}

	target := dir
	if test && strings.HasSuffix(clause, "_test") {
		target = dir + "_test"
	}
	if target == clause || !IsPackageName(target) || token.IsKeyword(target) {
		return "", false
	}

	return target, true
}

// packageDirName reports a directory Go names a package after.
func packageDirName(dir string) bool {
	if dir == "" || dir[0] == '_' || dir[0] == '.' {
		return false
	}
	switch dir {
	case "vendor", "testdata", "node_modules":
		return false
	}
	return IsPackageName(dir) && !token.IsKeyword(dir) && !majorVersionDir(dir)
}

// majorVersionDir reports a v2, v3 and the like, which a module uses in its path and not as a package name.
func majorVersionDir(dir string) bool {
	if len(dir) < 2 || dir[0] != 'v' {
		return false
	}
	for _, r := range dir[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
