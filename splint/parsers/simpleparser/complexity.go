package simpleparser

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func complexity(src *source, open, from, to int) *model.Complexity {
	lines := to - open + 1

	cyclomatic, cognitive := 1, 0
	depth, braces := 0, 0

	for i := from; i <= to && i < src.len(); i++ {
		code := src.codeLine(i)
		trimmed := strings.TrimSpace(code)
		if trimmed == "" {
			continue
		}

		closes := strings.Count(code, "}")
		opens := strings.Count(code, "{")
		if strings.HasPrefix(trimmed, "}") {
			depth -= closes
			if depth < 0 {
				depth = 0
			}
			closes = 0
		}

		branches := branchCount(code)
		cyclomatic += branches
		cognitive += branches * (1 + depth)
		braces += opens

		depth += opens - closes
		if depth < 0 {
			depth = 0
		}
	}

	return &model.Complexity{
		Cognitive:  cognitive,
		Cyclomatic: cyclomatic,
		Lines:      lines,
		Exits:      exits(src, from, to),
		Blocks:     braces,
	}
}

func branchCount(code string) int {
	var (
		count  int
		fors   int
		ranges int
	)

	for i := 0; i < len(code); i++ {
		c := code[i]

		if (c == '&' || c == '|') && i+1 < len(code) && code[i+1] == c {
			count++
			i++
			continue
		}

		if !isIdentifierByte(c) {
			continue
		}
		start := i
		for i < len(code) && isIdentifierByte(code[i]) {
			i++
		}
		if start > 0 && (isIdentifierByte(code[start-1]) || code[start-1] == '.') {
			continue
		}

		switch code[start:i] {
		case "if", "case":
			count++
		case "for":
			count++
			fors++
		case "range":
			count++
			ranges++
		}
		i--
	}

	if fors > 0 {
		count -= min(fors, ranges)
	}

	return count
}
