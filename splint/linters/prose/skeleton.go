package prose

import (
	"regexp"
	"strings"
)

var function = words(`
a an the this that these those it its itself they them their theirs
he she his her him hers we us our ours you your i me my mine one ones
is are was were be been being am s re
do does did done doing have has had having
and or but so nor yet for if then than when while where which who whom whose
what why how whether because since unless until although though whereas as
of to in on at by with from into onto over under about across through
between against during before after above below beside besides beyond
within without toward towards upon off out up down per via
not no none never only just also even still already too very much more most
less least enough almost nearly rather quite far
each every both either neither any some all other another same such own
two three four five many few several first second next last
can could may might must shall should will would ought
there here
`)

var subordinator = words(`
because since so which where while although though unless until
whereas whose whom
`)

var (
	span = regexp.MustCompile("`[^`]*`")

	link = regexp.MustCompile(`\]\([^)]*\)`)

	word = regexp.MustCompile(`[A-Za-z][A-Za-z'’-]*`)

	stop = regexp.MustCompile(`[.!?](?:\s|$)`)
)

func tokens(text string) []string {
	text = span.ReplaceAllString(text, " ")
	text = link.ReplaceAllString(text, "] ")
	return word.FindAllString(strings.ToLower(text), -1)
}

func mask(token string) string {
	if function[strings.Trim(token, "'’-")] {
		return token
	}
	return "X"
}

func content(skeleton []string) int {
	n := 0
	for _, slot := range skeleton {
		if slot == "X" {
			n++
		}
	}
	return n
}

func words(list string) map[string]bool {
	set := map[string]bool{}
	for _, one := range strings.Fields(list) {
		set[one] = true
	}
	return set
}
