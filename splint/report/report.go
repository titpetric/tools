package report

import (
	"sort"

	"github.com/titpetric/tools/splint/model"
)

type Report struct {
	Issues []model.Issue `json:"Issues" yaml:"Issues"`

	Linters []string `json:"Linters" yaml:"Linters"`
}

func New(reports ...model.LintReport) *Report {
	report := &Report{}
	for _, one := range reports {
		if one == nil {
			continue
		}
		report.Linters = append(report.Linters, one.Linter())
		for issue := range one.All() {
			report.Issues = append(report.Issues, issue)
		}
	}
	report.sort()
	return report
}

func (r *Report) Len() int {
	return len(r.Issues)
}

func (r *Report) Worst() model.Severity {
	worst := model.SeverityDebug
	for _, issue := range r.Issues {
		if issue.Severity > worst {
			worst = issue.Severity
		}
	}
	return worst
}

func (r *Report) Counts() map[string]int {
	counts := make(map[string]int, len(r.Linters))
	for _, issue := range r.Issues {
		counts[issue.Linter]++
	}
	return counts
}

type Breakdown struct {
	Linter string `json:"Linter" yaml:"Linter"`
	Total  int    `json:"Total" yaml:"Total"`

	Errors   int `json:"Errors" yaml:"Errors"`
	Warnings int `json:"Warnings" yaml:"Warnings"`
	Notices  int `json:"Notices" yaml:"Notices"`

	Rules []RuleCount `json:"Rules,omitempty" yaml:"Rules,omitempty"`
}

type RuleCount struct {
	Rule  string `json:"Rule" yaml:"Rule"`
	Count int    `json:"Count" yaml:"Count"`
}

func (r *Report) Breakdowns() []Breakdown {
	at := map[string]*Breakdown{}
	rules := map[string]map[string]int{}

	for _, issue := range r.Issues {
		one, known := at[issue.Linter]
		if !known {
			one = &Breakdown{Linter: issue.Linter}
			at[issue.Linter] = one
			rules[issue.Linter] = map[string]int{}
		}

		one.Total++
		switch {
		case issue.Severity >= model.SeverityError:
			one.Errors++
		case issue.Severity >= model.SeverityWarn:
			one.Warnings++
		default:
			one.Notices++
		}

		rule := issue.Rule
		if rule == "" {
			rule = issue.Linter
		}
		rules[issue.Linter][rule]++
	}

	var out []Breakdown
	for _, linter := range r.Linters {
		one, found := at[linter]
		if !found {
			continue
		}
		one.Rules = counted(rules[linter])
		out = append(out, *one)
	}

	return out
}

func (r *Report) Quiet() []string {
	found := map[string]bool{}
	for _, issue := range r.Issues {
		found[issue.Linter] = true
	}

	var out []string
	for _, linter := range r.Linters {
		if !found[linter] {
			out = append(out, linter)
		}
	}
	return out
}

func counted(rules map[string]int) []RuleCount {
	out := make([]RuleCount, 0, len(rules))
	for rule, count := range rules {
		out = append(out, RuleCount{Rule: rule, Count: count})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Rule < out[j].Rule
	})

	return out
}

func (r *Report) sort() {
	sort.SliceStable(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.Position.File != b.Position.File {
			return a.Position.File < b.Position.File
		}
		if a.Position.Line != b.Position.Line {
			return a.Position.Line < b.Position.Line
		}
		if a.Linter != b.Linter {
			return a.Linter < b.Linter
		}
		return a.Message < b.Message
	})
}

func Line(issue model.Issue) string {
	return issue.Position.Ref() + ": " + issue.RuleName() + ": " + issue.Message
}
