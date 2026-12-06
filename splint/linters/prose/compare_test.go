package prose

import (
	"strings"
	"testing"
)

func held(words int, grams map[string]int) *Counts {
	counts := &Counts{Grams: map[string]*Gram{}, Words: words}
	for key, count := range grams {
		counts.Grams[key] = &Gram{Skeleton: key, Count: count, Phrase: key, File: "a.go", Line: 1}
	}
	return counts
}

func TestCompareRate(t *testing.T) {
	found := Compare(
		held(1000, map[string]int{"is what": 10}),
		held(100000, map[string]int{"is what": 100}),
		Limits{Count: 1, Ratio: 1, Score: 0},
	)

	if len(found) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(found), found)
	}
	if got := found[0].Ratio; got != 10 {
		t.Errorf("ratio is %.1f, want 10", got)
	}
}

func TestCompareAbsent(t *testing.T) {
	found := Compare(
		held(1000, map[string]int{"beside": 10}),
		held(100000, nil),
		Limits{Count: 1, Ratio: 1, Score: 0},
	)

	if len(found) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(found), found)
	}
	if !found[0].Absent || found[0].Ratio != 0 {
		t.Errorf("a shape the baseline never used reads as %+v", found[0])
	}
	if got := shapeMessage(found[0]); !strings.Contains(got, "never writes it") {
		t.Errorf("the message reads %q, want it to say the baseline never writes the shape", got)
	}
}

func TestCompareRanksEvidence(t *testing.T) {
	found := Compare(
		held(1000, map[string]int{"thin": 3, "thick": 100}),
		held(100000, map[string]int{"thin": 1, "thick": 1000}),
		Limits{Count: 1, Ratio: 1, Score: 0},
	)

	if len(found) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(found), found)
	}
	if found[0].Skeleton != "thick" {
		t.Errorf("ranked %q first, want \"thick\": %+v", found[0].Skeleton, found)
	}
	if found[0].Ratio >= found[1].Ratio {
		t.Error("the case is only interesting when the first finding has the lower ratio")
	}
}

func TestCompareLimits(t *testing.T) {
	tree := held(1000, map[string]int{"rare": 2, "common": 50})
	baseline := held(100000, map[string]int{"rare": 1, "common": 4000})

	for name, limits := range map[string]Limits{
		"count": {Count: 10, Ratio: 1, Score: 0},
		"ratio": {Count: 1, Ratio: 100, Score: 0},
		"score": {Count: 1, Ratio: 1, Score: 1000},
	} {
		t.Run(name, func(t *testing.T) {
			for _, one := range Compare(tree, baseline, limits) {
				switch name {
				case "count":
					if one.Count < limits.Count {
						t.Errorf("%q cleared a count limit of %d with %d", one.Skeleton, limits.Count, one.Count)
					}
				case "ratio":
					if !one.Absent && one.Ratio < limits.Ratio {
						t.Errorf("%q cleared a ratio limit of %.0f with %.1f", one.Skeleton, limits.Ratio, one.Ratio)
					}
				case "score":
					if one.Score < limits.Score {
						t.Errorf("%q cleared a score limit of %.0f with %.2f", one.Skeleton, limits.Score, one.Score)
					}
				}
			}
		})
	}
}

func TestLikelihoodZero(t *testing.T) {
	if got := likelihood(10, 0, 1000, 100000); got <= 0 {
		t.Errorf("a shape the baseline never used scores %.2f, want more than nothing", got)
	}
	if got := likelihood(0, 0, 1000, 100000); got != 0 {
		t.Errorf("a shape neither corpus holds scores %.2f, want 0", got)
	}
	if got := likelihood(10, 1, 0, 0); got != 0 {
		t.Errorf("a measure over no prose scores %.2f, want 0", got)
	}
}

func TestLikelihoodEven(t *testing.T) {
	if got := likelihood(10, 1000, 1000, 100000); got > 0.000001 {
		t.Errorf("two equal rates score %.6f, want 0", got)
	}
}
