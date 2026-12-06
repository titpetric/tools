package simpleparser

import (
	"bytes"
	"go/build/constraint"
	"runtime"
	"strings"
)

func Included(name string, source []byte) bool {
	if !platformMatches(name) {
		return false
	}

	expr := constraintOf(source)
	if expr == nil {
		return true
	}
	return expr.Eval(satisfied)
}

func constraintOf(source []byte) constraint.Expr {
	var plusBuild constraint.Expr

	for rest := source; len(rest) > 0; {
		var line []byte
		if end := bytes.IndexByte(rest, '\n'); end >= 0 {
			line, rest = rest[:end], rest[end+1:]
		} else {
			line, rest = rest, nil
		}

		trimmed := strings.TrimSpace(string(line))
		if strings.HasPrefix(trimmed, "package ") {
			break
		}
		if !strings.HasPrefix(trimmed, "//") {
			continue
		}

		if expr, err := constraint.Parse(trimmed); err == nil {
			if constraint.IsGoBuild(trimmed) {
				return expr
			}
			if plusBuild == nil {
				plusBuild = expr
			} else {
				plusBuild = &constraint.AndExpr{X: plusBuild, Y: expr}
			}
		}
	}

	return plusBuild
}

func platformMatches(name string) bool {
	base := strings.TrimSuffix(name, ".go")
	base = strings.TrimSuffix(base, "_test")

	parts := strings.Split(base, "_")
	if len(parts) < 2 {
		return true
	}

	last := parts[len(parts)-1]
	if isArch(last) {
		if !satisfied(last) {
			return false
		}
		if len(parts) < 3 {
			return true
		}
		last = parts[len(parts)-2]
	}
	if isOS(last) {
		return satisfied(last)
	}

	return true
}

func satisfied(tag string) bool {
	switch tag {
	case runtime.GOOS, runtime.GOARCH:
		return true
	case "unix":
		return isUnix(runtime.GOOS)
	case "gc":
		return true
	}

	if strings.HasPrefix(tag, "go1.") {
		return true
	}

	return false
}

func isUnix(goos string) bool {
	switch goos {
	case "aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos",
		"ios", "linux", "netbsd", "openbsd", "solaris":
		return true
	}
	return false
}

func isOS(word string) bool {
	switch word {
	case "aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos",
		"ios", "js", "linux", "nacl", "netbsd", "openbsd", "plan9", "solaris",
		"wasip1", "windows", "zos":
		return true
	}
	return false
}

func isArch(word string) bool {
	switch word {
	case "386", "amd64", "amd64p32", "arm", "arm64", "arm64be", "armbe",
		"loong64", "mips", "mips64", "mips64le", "mips64p32", "mips64p32le",
		"mipsle", "ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390",
		"s390x", "sparc", "sparc64", "wasm":
		return true
	}
	return false
}
