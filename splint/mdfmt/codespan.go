package mdfmt

import (
	"errors"
)

var ErrCodeSpan = errors.New("formatting would change the content of a code span")

func sameCodeSpans(before, after []byte) bool {
	first, second := codeSpans(before), codeSpans(after)
	if len(first) != len(second) {
		return false
	}

	for i := range first {
		if first[i] != second[i] {
			return false
		}
	}

	return true
}
