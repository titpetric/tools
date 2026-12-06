package configcmd

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	yaml "github.com/goccy/go-yaml"

	settings "github.com/titpetric/tools/splint/config"
)

type kind int

const (
	kindBool kind = iota
	kindString
	kindInt
	kindFloat
	kindEnum
	kindList
	kindMap
	kindAllowance
	kindDeny
)

type field struct {
	title    string
	key      string
	help     string
	kind     kind
	enum     []string
	enumDesc map[string]string

	get  func(*settings.Config) value
	set  func(*settings.Config, value) error
	yaml func(*settings.Config) any
}

type value struct {
	flag bool
	text string
}

func (f field) state(cfg *settings.Config) value {
	return f.get(cfg)
}

func (f field) apply(cfg *settings.Config, v value) error {
	return f.set(cfg, v)
}

func (f field) yamlValue(cfg *settings.Config) any {
	return f.yaml(cfg)
}

func (f field) isList() bool {
	switch f.kind {
	case kindString, kindInt, kindFloat, kindList, kindMap, kindAllowance, kindDeny:
		return true
	}
	return false
}

func (v value) equal(other value, k kind) bool {
	switch k {
	case kindBool:
		return v.flag == other.flag
	case kindList, kindMap, kindAllowance, kindDeny:
		return slices.Equal(entries(v.text), entries(other.text))
	default:
		return strings.TrimSpace(v.text) == strings.TrimSpace(other.text)
	}
}

func entries(text string) []string {
	var out []string
	for _, entry := range strings.Split(text, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			out = append(out, entry)
		}
	}
	return out
}

func boolField(title, key, help string, get func(*settings.Config) bool, set func(*settings.Config, bool)) field {
	return field{
		title: title, key: key, help: help, kind: kindBool,
		get:  func(cfg *settings.Config) value { return value{flag: get(cfg)} },
		set:  func(cfg *settings.Config, v value) error { set(cfg, v.flag); return nil },
		yaml: func(cfg *settings.Config) any { return get(cfg) },
	}
}

func boolPtrField(title, key, help string, get func(*settings.Config) *bool, def bool, set func(*settings.Config, *bool)) field {
	read := func(cfg *settings.Config) bool {
		if p := get(cfg); p != nil {
			return *p
		}
		return def
	}
	return field{
		title: title, key: key, help: help, kind: kindBool,
		get: func(cfg *settings.Config) value { return value{flag: read(cfg)} },
		set: func(cfg *settings.Config, v value) error {
			flag := v.flag
			set(cfg, &flag)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return read(cfg) },
	}
}

func stringField(title, key, help string, get func(*settings.Config) string, set func(*settings.Config, string)) field {
	return field{
		title: title, key: key, help: help, kind: kindString,
		get:  func(cfg *settings.Config) value { return value{text: get(cfg)} },
		set:  func(cfg *settings.Config, v value) error { set(cfg, strings.TrimSpace(v.text)); return nil },
		yaml: func(cfg *settings.Config) any { return get(cfg) },
	}
}

func intField(title, key, help string, get func(*settings.Config) int, set func(*settings.Config, int)) field {
	return field{
		title: title, key: key, help: help, kind: kindInt,
		get: func(cfg *settings.Config) value { return value{text: strconv.Itoa(get(cfg))} },
		set: func(cfg *settings.Config, v value) error {
			n, err := strconv.Atoi(strings.TrimSpace(v.text))
			if err != nil || n < 0 {
				return fmt.Errorf("%s is %q, which is not a count", title, strings.TrimSpace(v.text))
			}
			set(cfg, n)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return get(cfg) },
	}
}

func floatField(title, key, help string, get func(*settings.Config) float64, set func(*settings.Config, float64)) field {
	return field{
		title: title, key: key, help: help, kind: kindFloat,
		get: func(cfg *settings.Config) value { return value{text: strconv.FormatFloat(get(cfg), 'g', -1, 64)} },
		set: func(cfg *settings.Config, v value) error {
			n, err := strconv.ParseFloat(strings.TrimSpace(v.text), 64)
			if err != nil || n < 0 || n > 1 {
				return fmt.Errorf("%s is %q, which is not a share between 0 and 1", title, strings.TrimSpace(v.text))
			}
			set(cfg, n)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return get(cfg) },
	}
}

func enumField(title, key, help string, options []string, desc map[string]string, get func(*settings.Config) string, set func(*settings.Config, string)) field {
	return field{
		title: title, key: key, help: help, kind: kindEnum, enum: options, enumDesc: desc,
		get: func(cfg *settings.Config) value { return value{text: get(cfg)} },
		set: func(cfg *settings.Config, v value) error {
			if !slices.Contains(options, v.text) {
				return fmt.Errorf("%s is %q, which is not %s", title, v.text, strings.Join(options, ", "))
			}
			set(cfg, v.text)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return get(cfg) },
	}
}

func listField(title, key, help string, get func(*settings.Config) []string, set func(*settings.Config, []string)) field {
	return field{
		title: title, key: key, help: help, kind: kindList,
		get:  func(cfg *settings.Config) value { return value{text: strings.Join(get(cfg), ", ")} },
		set:  func(cfg *settings.Config, v value) error { set(cfg, entries(v.text)); return nil },
		yaml: func(cfg *settings.Config) any { return get(cfg) },
	}
}

func mapField(title, key, help string, get func(*settings.Config) map[string]string, set func(*settings.Config, map[string]string)) field {
	return field{
		title: title, key: key, help: help, kind: kindMap,
		get: func(cfg *settings.Config) value { return value{text: joinMap(get(cfg))} },
		set: func(cfg *settings.Config, v value) error {
			out, err := parseMap(v.text)
			if err != nil {
				return fmt.Errorf("%s: %w", title, err)
			}
			set(cfg, out)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return mapSlice(get(cfg)) },
	}
}

func allowanceField(title, key, help string, get func(*settings.Config) []settings.FileAllowance, set func(*settings.Config, []settings.FileAllowance)) field {
	return field{
		title: title, key: key, help: help, kind: kindAllowance,
		get: func(cfg *settings.Config) value {
			var parts []string
			for _, entry := range get(cfg) {
				parts = append(parts, fmt.Sprintf("%s=%d", entry.Path, entry.MaxLines))
			}
			return value{text: strings.Join(parts, ", ")}
		},
		set: func(cfg *settings.Config, v value) error {
			out, err := parseAllowances(v.text)
			if err != nil {
				return fmt.Errorf("%s: %w", title, err)
			}
			set(cfg, out)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return allowanceSlice(get(cfg)) },
	}
}

func denyField(title, key, help string, get func(*settings.Config) []settings.DenyEntry, set func(*settings.Config, []settings.DenyEntry)) field {
	return field{
		title: title, key: key, help: help, kind: kindDeny,
		get: func(cfg *settings.Config) value {
			var parts []string
			for _, entry := range get(cfg) {
				if entry.Replacement == "" {
					parts = append(parts, entry.Prefix)
					continue
				}
				parts = append(parts, entry.Prefix+"="+entry.Replacement)
			}
			return value{text: strings.Join(parts, ", ")}
		},
		set: func(cfg *settings.Config, v value) error {
			out, err := parseDeny(v.text)
			if err != nil {
				return fmt.Errorf("%s: %w", title, err)
			}
			set(cfg, out)
			return nil
		},
		yaml: func(cfg *settings.Config) any { return denySlice(get(cfg)) },
	}
}

func joinMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+m[key])
	}
	return strings.Join(parts, ", ")
}

func parseMap(text string) (map[string]string, error) {
	out := map[string]string{}
	for _, entry := range entries(text) {
		name, path, ok := strings.Cut(entry, "=")
		name, path = strings.TrimSpace(name), strings.TrimSpace(path)
		if !ok || name == "" || path == "" {
			return nil, fmt.Errorf("%q is not name=import/path", entry)
		}
		out[name] = path
	}
	return out, nil
}

func mapSlice(m map[string]string) yaml.MapSlice {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	out := make(yaml.MapSlice, 0, len(keys))
	for _, key := range keys {
		out = append(out, yaml.MapItem{Key: key, Value: m[key]})
	}
	return out
}

func parseAllowances(text string) ([]settings.FileAllowance, error) {
	var out []settings.FileAllowance
	for _, entry := range entries(text) {
		path, max, ok := strings.Cut(entry, "=")
		path, max = strings.TrimSpace(path), strings.TrimSpace(max)
		lines, err := strconv.Atoi(max)
		if !ok || path == "" || err != nil || lines < 0 {
			return nil, fmt.Errorf("%q is not path=max-lines", entry)
		}
		out = append(out, settings.FileAllowance{Path: path, MaxLines: lines})
	}
	return out, nil
}

func allowanceSlice(allow []settings.FileAllowance) []yaml.MapSlice {
	out := make([]yaml.MapSlice, 0, len(allow))
	for _, entry := range allow {
		out = append(out, yaml.MapSlice{
			{Key: "path", Value: entry.Path},
			{Key: "max-lines", Value: entry.MaxLines},
		})
	}
	return out
}

func parseDeny(text string) ([]settings.DenyEntry, error) {
	var out []settings.DenyEntry
	for _, entry := range entries(text) {
		prefix, replacement, _ := strings.Cut(entry, "=")
		prefix, replacement = strings.TrimSpace(prefix), strings.TrimSpace(replacement)
		if prefix == "" {
			return nil, fmt.Errorf("%q names no prefix", entry)
		}
		out = append(out, settings.DenyEntry{Prefix: prefix, Replacement: replacement})
	}
	return out, nil
}

func denySlice(deny []settings.DenyEntry) []yaml.MapSlice {
	out := make([]yaml.MapSlice, 0, len(deny))
	for _, entry := range deny {
		item := yaml.MapSlice{{Key: "prefix", Value: entry.Prefix}}
		if entry.Replacement != "" {
			item = append(item, yaml.MapItem{Key: "replacement", Value: entry.Replacement})
		}
		out = append(out, item)
	}
	return out
}
