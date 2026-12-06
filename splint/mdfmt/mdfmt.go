package mdfmt

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

var skipDirs = map[string]bool{
	"vendor":       true,
	"node_modules": true,
	".git":         true,
	"testdata":     true,
}

type Options struct {
	SoftWraps bool
}

func Format(opts Options, source []byte) ([]byte, error) {
	front, body := frontMatter(source)

	if len(bytes.TrimSpace(body)) == 0 {
		return front, nil
	}

	out := &bytes.Buffer{}
	if len(front) > 0 {
		out.Write(front)
		out.WriteByte('\n')
	}
	if err := renderer(opts).Convert(body, out); err != nil {
		return nil, err
	}

	formatted := out.Bytes()
	if !sameCodeSpans(source, formatted) {
		return nil, ErrCodeSpan
	}

	return formatted, nil
}

func frontMatter(source []byte) (front, body []byte) {
	const fence = "---\n"

	if !bytes.HasPrefix(source, []byte(fence)) {
		return nil, source
	}

	rest := source[len(fence):]
	end := bytes.Index(rest, []byte("\n"+fence))
	if end < 0 {
		return nil, source
	}

	cut := len(fence) + end + len(fence) + 1
	return source[:cut], bytes.TrimLeft(source[cut:], "\n")
}

func FormatFile(opts Options, path string) (bool, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	formatted, err := Format(opts, source)
	if errors.Is(err, ErrCodeSpan) {
		return false, err
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	if bytes.Equal(source, formatted) {
		return false, nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	return true, os.WriteFile(path, formatted, info.Mode().Perm())
}

func Files(root string, recursive bool) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		if filepath.Ext(root) != ".md" {
			return nil, nil
		}
		return []string{root}, nil
	}

	var found []string
	cache := embedCache{}
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			switch {
			case path == root:
				return nil
			case skipDirs[entry.Name()], entry.Name()[0] == '.':
				return fs.SkipDir
			case !recursive:
				return fs.SkipDir
			}
			return nil
		}

		if filepath.Ext(path) != ".md" {
			return nil
		}

		for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
			if cache.embedded(dir, path) {
				return nil
			}
			if dir == root || dir == filepath.Dir(dir) {
				break
			}
		}

		found = append(found, path)
		return nil
	}

	if err := filepath.WalkDir(root, walk); err != nil {
		return nil, err
	}

	return found, nil
}
