// Package configcmd edits .splint.yml in a terminal setup screen.
package configcmd

import (
	"bytes"
	"fmt"
	"os"

	yaml "github.com/goccy/go-yaml"
)

// Change is a key and the value to write at it.
type Change struct {
	Path  []string
	Value any
}

// Patch writes changes into raw, keeping its comments, key order and unknown keys.
func Patch(raw []byte, changes []Change) ([]byte, error) {
	crlf := bytes.Contains(raw, []byte("\r\n"))
	if crlf {
		raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	}

	document := yaml.MapSlice{}
	comments := yaml.CommentMap{}
	if len(raw) > 0 {
		if err := yaml.UnmarshalWithOptions(raw, &document, yaml.UseOrderedMap(), yaml.CommentToMap(comments)); err != nil {
			return nil, fmt.Errorf("parse .splint.yml: %w", err)
		}
	}

	for _, change := range changes {
		document = setPath(document, change.Path, change.Value)
	}

	out, err := yaml.MarshalWithOptions(document,
		yaml.WithComment(comments), yaml.Indent(2), yaml.IndentSequence(true))
	if err != nil {
		return nil, fmt.Errorf("encode .splint.yml: %w", err)
	}

	if len(raw) == 0 {
		out = append([]byte("# splint configuration, written by \"splint config\".\n\n"), out...)
	}
	if crlf {
		out = bytes.ReplaceAll(out, []byte("\n"), []byte("\r\n"))
	}
	return out, nil
}

// setPath writes value at a path, keeping the order of the keys around it.
func setPath(document yaml.MapSlice, path []string, value any) yaml.MapSlice {
	if len(path) == 0 {
		return document
	}

	for i, item := range document {
		if item.Key != path[0] {
			continue
		}
		if len(path) == 1 {
			document[i].Value = value
			return document
		}
		child, ok := item.Value.(yaml.MapSlice)
		if !ok {
			child = yaml.MapSlice{}
		}
		document[i].Value = setPath(child, path[1:], value)
		return document
	}

	if len(path) == 1 {
		return append(document, yaml.MapItem{Key: path[0], Value: value})
	}
	return append(document, yaml.MapItem{
		Key:   path[0],
		Value: setPath(yaml.MapSlice{}, path[1:], value),
	})
}

// writeFile replaces a file through a temporary beside it, keeping its mode.
func writeFile(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	temp := path + ".tmp"

	if err := os.WriteFile(temp, data, mode); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		os.Remove(temp)
		return err
	}

	return nil
}
