package analyzer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/titpetric/tools/splint/parsers/analyzer"
)

func TestBuildTags(t *testing.T) {
	src := `
// +build debug
// +build linux

package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}`

	want := []string{"debug", "linux"}
	got := analyzer.BuildTags([]byte(src))

	assert.Equal(t, want, got)
}

func TestBuildTagsIgnoresAString(t *testing.T) {
	src := "package main\n\nconst doc = \"// +build linux\"\n"

	assert.Empty(t, analyzer.BuildTags([]byte(src)))
}
