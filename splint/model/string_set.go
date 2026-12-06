package model

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var majorVersion = regexp.MustCompile(`/v([2-9]|[1-9][0-9]+)$`)

var dottedVersion = regexp.MustCompile(`\.v[0-9]+$`)

type StringSet map[string][]string

func NewStringSet() StringSet {
	return make(StringSet)
}

func (i *StringSet) Keys() []string {
	keys := make([]string, 0, len(*i))
	for key := range *i {
		keys = append(keys, key)
	}

	sort.Strings(keys)
	return keys
}

func (i *StringSet) Add(key string, lits ...string) {
	data := *i
	if data == nil {
		data = make(StringSet)
	}
	if set, ok := data[key]; ok {
		for _, lit := range lits {
			if slices.Contains(set, lit) {
				return
			}
			set = append(set, lit)
		}

		data[key] = set
		return
	}
	data[key] = lits[:]
	*i = data
}

func (i StringSet) Get(key string) []string {
	values, ok := i[key]
	if !ok || values == nil {
		return nil
	}

	sorted := make([]string, len(values))
	copy(sorted, values)
	sort.Strings(sorted)
	return sorted
}

func (i StringSet) All() []string {
	result := []string{}
	for _, key := range i.Keys() {
		result = append(result, i[key]...)
	}
	return result
}

func (i StringSet) Map(imports []string) (map[string]string, []error) {
	warnings := []error{}
	warningSeen := map[string]bool{}

	addWarning := func(warning error) {
		msg := warning.Error()
		if _, seen := warningSeen[msg]; !seen {
			warningSeen[msg] = true
			warnings = append(warnings, warning)
		}
	}

	cleanPackageName := func(name string) (string, bool) {
		clean := name
		clean = strings.ReplaceAll(clean, "_", "")
		return clean, name == clean
	}

	result := map[string]string{}
	for _, imported := range imports {
		var short, long string

		aliased := strings.Contains(imported, " ")
		if aliased {
			line := strings.Split(imported, " ")
			short, long = line[0], strings.Trim(line[1], `"`)
		} else {
			long = strings.Trim(imported, `"`)
			short = path.Base(long)
		}

		if short == "C" {
			continue
		}

		if short == "_" {
			continue
		}

		if !aliased && majorVersion.MatchString(long) {
			short = path.Base(majorVersion.ReplaceAllString(long, ""))
		}

		if strings.HasSuffix(short, "_test") {
			clean, ok := cleanPackageName(short[:len(short)-5])
			if !ok {
				addWarning(fmt.Errorf("Alias %s should be %s_test", short, clean))
			}
			continue
		}

		clean, ok := cleanPackageName(short)
		if !ok {
			addWarning(fmt.Errorf("Alias %s should be %s", short, clean))
			continue
		}

		val, ok := result[clean]

		if ok && val != long {
			warning := "Import conflict for %s, "
			if len(val) < len(long) {
				warning += val + " != " + long
			} else {
				warning += long + " != " + val
			}
			addWarning(fmt.Errorf(warning, short))
		}

		result[clean] = long
	}

	return result, warnings
}
