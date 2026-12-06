package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/titpetric/tools/ruleslint/model"
)

// report writes a line per failing check, then the counts of the run.
func report(w io.Writer, file, name string, checks model.Checks) {
	for _, one := range checks {
		if !one.OK {
			fmt.Fprintln(w, line(one, file, one.Detail))
		}
	}
	if name == "" {
		name = "ruleslint"
	}
	fmt.Fprintf(w, "%s: %d checks, %d failed\n", name, len(checks), checks.Failed())
}

// jsonReport is the run as JSON: the rule file, every check and the failure count.
type jsonReport struct {
	RuleFile string       `json:"rule_file"`
	Name     string       `json:"name"`
	Checks   model.Checks `json:"checks"`
	Failed   int          `json:"failed"`
}

// writeJSON writes the run as one JSON object for ingest.
func writeJSON(w io.Writer, file, name string, checks model.Checks) error {
	if name == "" {
		name = "ruleslint"
	}
	body, err := json.MarshalIndent(jsonReport{file, name, checks, checks.Failed()}, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(body))
	return err
}

// line writes one check as "<file>:<line>: <path>: <text>", for an editor to jump by.
func line(one model.Check, file, text string) string {
	if one.Path == "" {
		return fmt.Sprintf("%s:%d: %s", file, one.Line, text)
	}
	return fmt.Sprintf("%s:%d: %s: %s", file, one.Line, one.Path, text)
}
