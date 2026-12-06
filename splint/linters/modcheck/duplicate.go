package modcheck

import (
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/gomod"
	"github.com/titpetric/tools/splint/model"
)

type duplicate struct {
	Base string

	Versions int
	Linked   []string

	Size     int64
	Overhead int64

	sizes []int64
}

func duplicates(sums []model.Sum, sizes map[string]int64) []duplicate {
	byBase := map[string]*duplicate{}

	for _, sum := range sums {
		base := gomod.Base(sum.Path)

		entry, seen := byBase[base]
		if !seen {
			entry = &duplicate{Base: base}
			byBase[base] = entry
		}

		entry.Versions++
		if !sum.Zip {
			continue
		}

		entry.Linked = append(entry.Linked, linked(base, sum))
		if size := sizes[sum.Path+"@"+sum.Version]; size > 0 {
			entry.sizes = append(entry.sizes, size)
		}
	}

	out := make([]duplicate, 0, len(byBase))
	for _, entry := range byBase {
		if entry.Versions < 2 {
			continue
		}

		sort.Slice(entry.sizes, func(i, j int) bool { return entry.sizes[i] > entry.sizes[j] })
		for i, size := range entry.sizes {
			entry.Size += size
			if i > 0 {
				entry.Overhead += size
			}
		}

		out = append(out, *entry)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Base < out[j].Base })

	return out
}

func linked(base string, sum model.Sum) string {
	if suffix := strings.TrimPrefix(sum.Path, base+"/"); suffix != sum.Path {
		return suffix + " " + sum.Version
	}
	return sum.Version
}
