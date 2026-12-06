package godoc

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/titpetric/tools/splint/model"
)

var restateVerbs = words(`
is are was were be
returns return answers answer gives give provides provide
reports report says say states state tells tell
holds hold carries carry names name
reads read writes write sets set gets get
makes make builds build creates create returns
does do performs perform runs run executes execute
wraps wrap
`)

var stopWords = words(`
a an the this that these those it its they them their
of to in on at by with from into over under for and or but
as if then than when while where which who whose what why how
not no only just also even very more most less many much few several
each every both either any some all other another same such own
can could may might must shall should will would
there here one two three
`)

var camel = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func Restates(decl *model.Declaration, doc string) bool {
	if decl.Kind != model.FuncKind {
		return false
	}
	if len(decl.Names) > 1 {
		return false
	}

	sentence, rest := firstSentence(doc)
	if sentence == "" || rest != "" {
		return false
	}

	left := content(sentence)
	if len(left) == 0 {
		return false
	}

	if !strings.EqualFold(left[0], decl.Name) {
		return false
	}

	known := vocabulary(decl)
	for _, word := range left[1:] {
		word = strings.ToLower(word)
		if restateVerbs[word] || known[word] {
			continue
		}
		return false
	}

	return true
}

func vocabulary(decl *model.Declaration) map[string]bool {
	known := map[string]bool{}

	add := func(text string) {
		for _, word := range content(camel.ReplaceAllString(text, "$1 $2")) {
			known[strings.ToLower(word)] = true
		}
	}

	add(decl.Name)
	add(decl.Receiver)
	add(decl.Type)
	for _, one := range decl.Arguments {
		add(one)
	}
	for _, one := range decl.Returns {
		add(one)
	}

	return known
}

func content(text string) []string {
	var found []string
	for _, word := range strings.Fields(text) {
		word = strings.Trim(word, ".,:;!?()[]{}\"'`*")
		if word == "" || stopWords[strings.ToLower(word)] {
			continue
		}
		if !unicode.IsLetter(rune(word[0])) {
			continue
		}
		found = append(found, word)
	}
	return found
}

func firstSentence(doc string) (sentence, rest string) {
	doc = strings.TrimSpace(doc)
	if cut := strings.Index(doc, "\n\n"); cut >= 0 {
		return strings.TrimSpace(doc[:cut]), strings.TrimSpace(doc[cut:])
	}

	for i, r := range doc {
		if r != '.' && r != '!' && r != '?' {
			continue
		}

		if i+1 < len(doc) && doc[i+1] != ' ' && doc[i+1] != '\n' {
			continue
		}
		return strings.TrimSpace(doc[:i+1]), strings.TrimSpace(doc[i+1:])
	}

	return doc, ""
}

func words(list string) map[string]bool {
	set := map[string]bool{}
	for _, one := range strings.Fields(list) {
		set[one] = true
	}
	return set
}
