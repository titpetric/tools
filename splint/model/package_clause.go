package model

import (
	"go/token"
	"strings"
)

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
