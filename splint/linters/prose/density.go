package prose

import (
	"math"
	"sort"
	"strings"
)

type Density struct {
	Blocks int
	Words  int

	BlockWords int

	SentenceWords int
	P90Words      int

	Subordinators float64
	Commas        float64

	Stacked float64
}

func Measure(corpus *Corpus) Density {
	density := Density{Blocks: len(corpus.Blocks)}

	var (
		blockWords    []int
		sentenceWords []int
		subordinators int
		commas        int
		stacked       int
	)

	for _, block := range corpus.Blocks {
		count := len(tokens(block.Text))
		if count == 0 {
			continue
		}

		density.Words += count
		blockWords = append(blockWords, count)
		commas += strings.Count(block.Text, ",")

		for _, sentence := range sentences(block.Text) {
			if n := len(tokens(sentence)); n > 0 {
				sentenceWords = append(sentenceWords, n)
			}
		}

		found := 0
		for _, token := range tokens(block.Text) {
			if subordinator[token] {
				found++
			}
		}
		subordinators += found
		if found > 1 {
			stacked++
		}
	}

	density.BlockWords = median(blockWords)
	density.SentenceWords = median(sentenceWords)
	density.P90Words = percentile(sentenceWords, 0.9)
	density.Subordinators = per(subordinators, density.Words, 1000)
	density.Commas = per(commas, density.Words, 1000)
	density.Stacked = per(stacked, len(blockWords), 100)

	return density
}

func sentences(text string) []string {
	var (
		out  []string
		from int
	)
	for _, at := range stop.FindAllStringIndex(text, -1) {
		if abbreviated(text[:at[0]+1]) {
			continue
		}
		out = append(out, text[from:at[1]])
		from = at[1]
	}

	if rest := strings.TrimSpace(text[from:]); rest != "" || len(out) == 0 {
		out = append(out, text[from:])
	}

	return out
}

var abbreviations = words(`
e.g. i.e. etc. vs. cf. al. ca. approx. resp. viz. no. fig. eq. ch. sec.
mr. mrs. ms. dr. prof. st. jr. sr. inc. ltd. co.
`)

func abbreviated(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return false
	}

	last := strings.ToLower(fields[len(fields)-1])
	if abbreviations[last] {
		return true
	}

	trimmed := strings.TrimSuffix(last, ".")
	return len(trimmed) == 1 && trimmed != "i" && trimmed != "a"
}

func median(values []int) int {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]int(nil), values...)
	sort.Ints(sorted)
	return sorted[len(sorted)/2]
}

func percentile(values []int, share float64) int {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]int(nil), values...)
	sort.Ints(sorted)
	at := int(math.Floor(share * float64(len(sorted))))
	if at >= len(sorted) {
		at = len(sorted) - 1
	}
	return sorted[at]
}

func per(part, whole, scale int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole) * float64(scale)
}
