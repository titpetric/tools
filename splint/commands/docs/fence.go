package docs

import (
	"strings"
)

func fenceCodeBlocks(doc string) string {
	var (
		out    []string
		block  []string
		blanks int
	)

	flush := func() {
		if len(block) == 0 {
			return
		}

		out = append(out, "```go")
		for _, line := range block {
			out = append(out, strings.TrimPrefix(line, "\t"))
		}
		out = append(out, "```")

		for range blanks {
			out = append(out, "")
		}

		block, blanks = nil, 0
	}

	for _, line := range strings.Split(doc, "\n") {
		switch {
		case strings.HasPrefix(line, "\t"):
			for range blanks {
				block = append(block, "")
			}
			blanks = 0
			block = append(block, line)

		case strings.TrimSpace(line) == "" && len(block) > 0:
			blanks++

		default:
			flush()
			out = append(out, line)
		}
	}
	flush()

	return strings.Join(out, "\n")
}
