package model

import (
	"strings"
)

func TypeRef(name string) string {
	if strings.HasPrefix(name, "...") {
		name = name[3:]
	}

	if strings.HasPrefix(name, "[") || strings.HasPrefix(name, "map[") {
		name = strings.SplitN(name, "]", 2)[1]
	}

	if open := strings.IndexByte(name, '['); open >= 0 && strings.HasSuffix(name, "]") {
		name = name[:open]
	}

	return strings.TrimPrefix(name, "*")
}
