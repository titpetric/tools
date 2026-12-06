package simpleparser

import (
	"strings"
)

type source struct {
	name string

	lines []string

	read []lineInfo
}

type lineInfo struct {
	code string

	commentAt int32

	comment bool

	raw bool
}

func newSource(name string, data []byte) *source {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	src := &source{
		name:  name,
		lines: lines,
		read:  make([]lineInfo, len(lines)),
	}

	var open openState
	for i, line := range lines {
		code, at, next := strip(line, open)

		src.read[i] = lineInfo{
			code:      code,
			commentAt: int32(at),
			raw:       next.raw,
			comment:   wholeComment(line, code, open, next),
		}
		open = next
	}

	return src
}

func wholeComment(line, code string, before, after openState) bool {
	if strings.TrimSpace(code) != "" || after.raw {
		return false
	}

	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") ||
		before.comment || strings.HasSuffix(trimmed, "*/")
}

func (s *source) len() int {
	return len(s.lines)
}

func (s *source) line(i int) string {
	if i < 0 || i >= len(s.lines) {
		return ""
	}
	return s.lines[i]
}

func (s *source) codeLine(i int) string {
	if i < 0 || i >= len(s.read) {
		return ""
	}
	return s.read[i].code
}

func (s *source) rawOpen(i int) bool {
	return i >= 0 && i < len(s.read) && s.read[i].raw
}

func (s *source) isComment(i int) bool {
	return i >= 0 && i < len(s.read) && s.read[i].comment
}

func (s *source) split(i int) (code, comment string) {
	line := s.line(i)
	at := -1
	if i >= 0 && i < len(s.read) {
		at = int(s.read[i].commentAt)
	}
	if at < 0 || at > len(line) {
		return line, ""
	}
	return line[:at], line[at:]
}

func (s *source) text(from, to int) string {
	if from < 0 {
		from = 0
	}
	if to >= len(s.lines) {
		to = len(s.lines) - 1
	}
	if from > to {
		return ""
	}
	return strings.Join(s.lines[from:to+1], "\n")
}

func (s *source) declText(from, to int) string {
	if from < 0 {
		from = 0
	}
	if to >= len(s.lines) {
		to = len(s.lines) - 1
	}
	if from > to {
		return ""
	}

	last := s.lines[to]
	if to < len(s.read) && !s.read[to].raw {
		at := int(s.read[to].commentAt)
		if at >= 0 && at <= len(last) && strings.TrimSpace(s.read[to].code[at:]) == "" {
			comment := last[at:]
			last = strings.TrimRight(last[:at], " \t") + "\t" + comment
			if strings.HasPrefix(comment, "//") {
				last += "\n"
			}
		}
	}

	if from == to {
		return last
	}
	lines := make([]string, 0, to-from+1)
	lines = append(lines, s.lines[from:to]...)
	return strings.Join(append(lines, last), "\n")
}

func strip(line string, open openState) (string, int, openState) {
	if open == (openState{}) && !strings.ContainsAny(line, "\"`'/") {
		return line, -1, open
	}

	out := []byte(line)
	comment := -1

	var (
		inString bool
		inRune   bool
	)
	inBlockComment, inRaw := open.comment, open.raw

	for i := 0; i < len(out); i++ {
		c := out[i]

		switch {
		case inBlockComment:
			if c == '*' && i+1 < len(out) && out[i+1] == '/' {
				out[i], out[i+1] = ' ', ' '
				i++
				inBlockComment = false
				continue
			}
			out[i] = ' '

		case inRaw:
			if c == '`' {
				inRaw = false
			}
			out[i] = ' '

		case inString:
			if c == '\\' && i+1 < len(out) {
				out[i], out[i+1] = ' ', ' '
				i++
				continue
			}
			if c == '"' {
				inString = false
			}
			out[i] = ' '

		case inRune:
			if c == '\\' && i+1 < len(out) {
				out[i], out[i+1] = ' ', ' '
				i++
				continue
			}
			if c == '\'' {
				inRune = false
			}
			out[i] = ' '

		default:
			switch {
			case c == '/' && i+1 < len(out) && out[i+1] == '/':
				comment = i
				for ; i < len(out); i++ {
					out[i] = ' '
				}
				return string(out), comment, openState{}
			case c == '/' && i+1 < len(out) && out[i+1] == '*':
				if comment < 0 {
					comment = i
				}
				out[i], out[i+1] = ' ', ' '
				i++
				inBlockComment = true
			case c == '"':
				inString = true
				out[i] = ' '
			case c == '`':
				inRaw = true
				out[i] = ' '
			case c == '\'':
				inRune = true
				out[i] = ' '
			}
		}
	}

	return string(out), comment, openState{comment: inBlockComment, raw: inRaw}
}

type openState struct {
	comment bool

	raw bool
}

func (s *source) codeLines() int {
	count := 0

	for i := range s.read {
		if s.read[i].comment || strings.TrimSpace(s.line(i)) == "" {
			continue
		}
		count++
	}

	return count
}

func (s *source) generated() bool {
	for i := 0; i < s.len(); i++ {
		line := strings.TrimSpace(s.line(i))
		if strings.HasPrefix(line, "package ") {
			return false
		}
		if strings.HasPrefix(line, "// Code generated ") && strings.HasSuffix(line, " DO NOT EDIT.") {
			return true
		}
	}

	return false
}
