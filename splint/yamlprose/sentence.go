package yamlprose

import (
	"regexp"
	"strings"
)

func Sentence(value string) bool {
	value = strings.TrimSpace(value)

	words := strings.Fields(value)
	if len(words) < 3 {
		return false
	}
	if command.MatchString(value) {
		return false
	}

	var held int
	for _, word := range words {
		if data.MatchString(word) {
			return false
		}
		if function[strings.ToLower(strings.Trim(word, ".,:;!?()\"'`"))] {
			held++
		}
	}

	return held > 0
}

var (
	data = regexp.MustCompile(`[/\\${}<>|*=]|^-{1,2}\w|@|::|\d+\.\d+|\.(?:go|md|yml|yaml|json|sql|php|sh|ts|js|css|html|tpl|puml|svg)$`)

	command = regexp.MustCompile(`^(?:go|git|docker|npm|npx|task|atkins|splint|mdox|php|composer|make|bash|sh|curl|cd|rm|cp|mv|find|cat|echo|test|if|for|while)\b`)
)

var function = words(`
a an the this that these those it its they them their
is are was were be been being am
and or but so nor for if then than when while where which who whose what why how
of to in on at by with from into over under about across through
between against during before after above below beside within without
not no never only just also even still already too very more most less
each every both either any some all other another same such own
can could may might must shall should will would
there here
`)

func words(list string) map[string]bool {
	set := map[string]bool{}
	for _, one := range strings.Fields(list) {
		set[one] = true
	}
	return set
}
