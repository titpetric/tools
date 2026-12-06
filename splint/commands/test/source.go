package test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type source struct {
	root string

	base string
}

type change struct {
	Path    string
	OldPath string
	Status  byte
}

func newSource(ctx context.Context, opts Options) (*source, error) {
	root, err := filepath.Abs(opts.SourcePath)
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(root); err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", opts.SourcePath)
	}

	if _, err := git(ctx, root, "rev-parse", "--show-toplevel"); err != nil {
		return nil, fmt.Errorf("%s is not in a git checkout: %w", opts.SourcePath, err)
	}

	base := opts.Base
	if base == "" {
		base = "HEAD"
	}
	if _, err := git(ctx, root, "rev-parse", "--verify", base+"^{commit}"); err != nil {
		return nil, fmt.Errorf("no revision %s: %w", base, err)
	}

	return &source{root: root, base: base}, nil
}

func (s *source) module(dir string) (string, string) {
	abs := filepath.Join(s.root, dir)
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			rel, err := filepath.Rel(d, abs)
			if err != nil {
				return d, "."
			}
			return d, rel
		}
		if parent := filepath.Dir(d); parent == d {
			return s.root, dir
		}
	}
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

func (s *source) changes(ctx context.Context) ([]change, error) {
	out, err := git(ctx, s.root, "diff", "--relative", "--name-status", "-M", "--diff-filter=ACDMRT", s.base, "--", ".")
	if err != nil {
		return nil, err
	}

	var changes []change
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			continue
		}

		status := fields[0][0]
		one := change{Status: status, Path: fields[len(fields)-1]}
		if status == 'R' || status == 'C' {
			one.OldPath = fields[1]
		}
		if relevant(one.Path) {
			changes = append(changes, one)
		}
	}

	out, err = git(ctx, s.root, "ls-files", "--others", "--exclude-standard", "--", ".")
	if err != nil {
		return nil, err
	}
	for _, path := range strings.Split(strings.TrimSpace(out), "\n") {
		if path != "" && relevant(path) {
			changes = append(changes, change{Status: 'A', Path: path})
		}
	}

	return changes, nil
}

func relevant(path string) bool {
	if !strings.HasSuffix(path, ".go") {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if part == "vendor" || part == "testdata" {
			return false
		}
		if strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_") {
			return false
		}
	}
	return true
}

func (s *source) oldFile(ctx context.Context, path string) ([]byte, bool, error) {
	spec := s.base + ":./" + filepath.ToSlash(path)
	cmd := exec.CommandContext(ctx, "git", "-C", s.root, "show", spec)
	data, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 128 {
			return nil, false, nil
		}
		return nil, false, err
	}
	return data, true, nil
}
