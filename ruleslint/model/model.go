// Package model holds a rule file as a tree, and the checks a run of it emits.
package model

// Config is a parsed rule file: the name of the structure, the directories it
// describes and the commands that lint them.
type Config struct {
	Name    string
	Dirs    []*Dir
	Linters []Linter
}

// Dir names the paths that exist under a "dir <pattern>" block. The root block
// of a file writes no pattern.
type Dir struct {
	Pattern  string
	Line     int
	Optional bool // the "?" prefix: an absent directory fails no check
	Rest     bool // the "..." line: a path no entry names passes
	Entries  []*Entry
	Skips    []Skip // paths the block takes out of its input
}

// Skip names paths a dir block ignores: a matched file takes no rule, and a
// matched directory takes everything under it.
type Skip struct {
	Pattern string
	Line    int
}

// Entry holds one path pattern of a dir block and the rules written under it.
type Entry struct {
	Pattern  string
	Line     int
	Optional bool // the "?" prefix: an absent path fails no check
	Rules    []Rule
}

// Rule names the text every file an entry matches holds, or holds nowhere with
// Deny.
type Rule struct {
	Text string
	Line int
	Deny bool
}

// Key is the rule as the file writes it: require or deny.
func (r Rule) Key() string {
	if r.Deny {
		return "deny"
	}
	return "require"
}

// Linter holds one command line of the linters block.
type Linter struct {
	Command string
	Line    int
}

// Check reports one rule applied to one path, and what the path failed.
type Check struct {
	Line   int    `json:"line"`             // the rule file line that states the rule
	Path   string `json:"path"`             // the path checked, relative to the tree root
	Rule   string `json:"rule"`             // the rule as the file writes it
	Detail string `json:"detail,omitempty"` // what failed, empty when the check passed
	OK     bool   `json:"ok"`
}

// Checks holds what a run emitted, in rule file order.
type Checks []Check

// Failed counts the checks that did not pass.
func (c Checks) Failed() int {
	n := 0
	for _, one := range c {
		if !one.OK {
			n++
		}
	}
	return n
}
