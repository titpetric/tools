# splint

A data model of Go source, two parsers that fill it, and a linting framework over the top.

The model is a schema. It imports only the standard library, and a linter written against it links the model alone. A parser fills the model and a linter reads it, and each works through the model.

The command runs in a pipeline. It exits on a code a job branches on. It renders the one report three ways for the three readers a check has: the pipeline that gates on it, the operator watching a terminal, and whoever reads the artifact afterwards. Where the output goes decides which rendering a run produces. One command line serves all three.

## Earlier tools

splint holds the work of three earlier tools of ours:

- [go-fsck](https://github.com/titpetric/exp/tree/main/cmd/go-fsck) - the extract/lint/docs/coverage/diff toolchain over the same document model. Every subcommand is here now, and a document it wrote still loads.
- [gofsck](https://github.com/titpetric/tools/tree/main/gofsck) - the single-pass package layout analyser. Its six checks (pairing, coverage, grouping, wraphandler, filecheck, visibility) run here as linters.
- [go-ddd-stats](https://github.com/titpetric/exp/tree/main/cmd/go-ddd-stats) - the per file size report. `splint sizes` writes the same JSON and the same d2 histogram off the document, and one walk of the tree serves both.

It also covers the jobs of these common tools:

| Tool                | What splint does                                                                                                                              |
|---------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `goimports`         | `splint fix` adds the missing imports and drops the unused ones, resolved against the tree                                                    |
| `goimports-reviser` | the same pass writes the block in the configured group order                                                                                  |
| `gofumpt`           | gofmt runs in `splint fix`; gofumpt, a stricter gofmt, rarely rewrites a file. Formatting rules under the same philosophy may land here later |
| `golangci-lint`     | the sixteen linters here, a smaller and more opinionated set                                                                                  |

## Install

```bash
go install github.com/titpetric/tools/splint@main
```

## Use

```bash
splint ./...                          # lint everything below here
splint fix ./...                      # rewrite imports and comments, format files, and report nothing
splint --fix ./...                    # rewrite and format, then report what is left
splint docs ./... > docs/api.md       # render the tree as an API reference
splint coverage --input splint.json   # report the coverage a document carries
splint diff --old a.json --new b.json # what a release takes away
splint sizes --input splint.json       # every file with its byte size, as JSON
splint test ./...                     # run the tests the working tree changed
splint --save ./...                   # extract a document to splint.json, and judge nothing
splint -C ../oida ./...               # lint another tree
splint --parser=simpleparser ./...    # read it without building a syntax tree
splint --linters godoc,imports ./...  # run two of the sixteen
splint --output model.json ./...      # keep the document under another name
splint --input model.json             # lint a document read back from a file
splint --include-tests --save ./...   # keep the test packages in what is written
splint ./... --json                   # the findings as JSON, no rendering
splint ./... --yaml                   # the same, as YAML
splint --schema ./...                 # write the tree as a JSON Schema
splint --stats ./...                   # what the linters measured
splint --offline ./...                # never ask the module proxy
splint config                         # edit .splint.yml in a setup screen
```

A flag reads the same before the pattern or after it. The exit code is 0 for a clean run, 1 when a linter reported something, and 2 when the run itself failed. A pipeline can tell a finding from a failure.

`--linters none` runs no linter at all, which is the extract: splint parses the tree and writes the document, and the run exits 0 on any tree. A job that needs only the document calls this.

`--save` writes the parsed document to `splint.json` beside the source tree, and runs no linter: a run given `--save` is there for the document it writes, and its exit code covers the parse alone. `--output` names another file, resolved against the directory the command ran in. With `-C` pointing at another tree, `--save` writes beside that tree and `--output` still writes where the command was run.

Every run parses the tree. `--input` is the one way to read a document a previous run wrote. A second run is then quick. Over oida:

| Run                      | Time  |
|--------------------------|-------|
| parsed                   | 637ms |
| read back with `--input` | 12ms  |

Every run without `--input` parses the tree, even with a `splint.json` beside it. A job that extracts twice gets the second document, and the second run reports the tree it read.

`--include-tests` decides what the written document keeps. Every parse reads the test files, because `pairing` and `coverage` check them. A document written without the flag leaves out the test packages and every declaration from a `_test.go` file.

`splint --help` prints a page: what the tool is, how to call it, every flag with its default, and runs worth copying. A terminal gets it in colour and anything else gets it as markdown; `splint --help > docs/splint.md` writes that markdown.

## splint config

`splint config` opens `.splint.yml` in a terminal setup screen. Every section of the file is there, each setting on its own row. The row under the cursor holds a line of help and, for a choice, a description of the selected option.

```shell
splint config
splint config -C ../oida
```

Up and down move between rows. Left and right collapse a section or cycle a choice. Space toggles a boolean. Typing edits a value. Enter on a section folds it. F10 or Ctrl+S writes the file and exits. Esc leaves without writing, asking once before a discard loses an edit. Ctrl+C quits. The screen checks a value when it writes it. A bad one leaves the screen open with the error on the status line.

The screen writes only the settings that changed. The rest of the file keeps its comments, its key order and any key the screen does not know. A tree with no `.splint.yml` gets one holding the changed settings alone. Replacing a structured value such as `imports.aliases`, `filecheck.allow` or `importpolicy.deny` replaces that node. A comment inside the replaced node does not survive.

The command needs a terminal on both ends. Redirected output or input stops it with the path to edit by hand. A file that does not parse stops it before the screen opens. The parse error names the line.

## splint fix

`splint fix ./...` rewrites every import block that differs from the one the rules describe, rewrites the doc comments the comment policy asks about, and formats every file it reads. `splint --fix ./...` does the same and then lints the tree the rewrite left. The report lists the findings that remain.

Under `comments.exported: godoc` an exported comment keeps prose up to the first line that ends in punctuation and loses the prose after it. The fixer leaves the comments of a tree with no `comments` section alone. Blank lines, indented examples, fenced code blocks and `//go:` directives stay. `exported: none` deletes every ordinary comment in the file and keeps build constraints, `//line`, `//export` and a cgo preamble. The fixer skips a generated file. `unexported: one-line` and `unexported: delete` reach the comment above an unexported function. `markdown` reports and never rewrites. The full policy is under [Configuration](#configuration).

The formatting is gofmt's, applied through `go/format` after the fixer splices the block in. The fixer formats because the workspace runs gofmt through this command - the shared `atkins go:fmt` task is this command - and because a file whose block is already right still gets its struct fields aligned. A run says which files it rewrote and which it only formatted, and the `imports.fixed` counter counts only the files whose import block changed. A file that does not parse keeps its block rewrite and skips formatting: the compiler reports the syntax error. The fixer leaves a generated file byte for byte unchanged.

The fixer reads the tree with the simple parser unless `--parser` names one. A file that is missing an import it needs does not compile. The fixer exists to repair that file. The ast parser resolves a tree through the toolchain and often fails on such a file. Reading the text also costs a tenth of the time over the same tree. An editor runs a formatter on every save.

Either parser answers the same. The ast parser reads the import declarations and the generated marker off the file's own bytes. The package loader returns a cgo file in a form its author never wrote: the toolchain preprocesses it first, `import "C"` disappears, an import of `"unsafe"` takes its place, cgo's own generated header goes on top, and the line numbers belong to a file that only exists inside the build.

A file that imports nothing is valid Go. The fixer leaves it unchanged.

### Markdown

`splint fix` also writes every `.md` file under the source path in one format: goldmark parses it, markdownfmt renders it, and a fenced `go` block goes through gofmt. A leading `---` front matter block passes through as the file holds it.

No rule reports a file as unformatted. `markdown.soft-wraps: true` in `.splint.yml` keeps the line breaks inside a paragraph; the default joins them. A heading level, a list marker, the width of a table and a run of spaces are decisions nobody should spend a review on. The fixer settles them and names the files it moved. What a formatter cannot settle is what `prose` reports.

The default format joins the lines of a paragraph. An author's break inside a paragraph means nothing in markdown. A reworded sentence then diffs as a sentence. With `soft-wraps` on, the break is kept and the rest of the paragraph is still settled. A run of two spaces or more comes back as two, which is goldmark's treatment.

This replaces `mdox fmt`. The output matches it byte for byte on 298 of the 300 markdown files in this workspace; the two that differ hold a code span whose content is a backticked word, written `config`, and mdox flattens it to `config` and loses the escaping.

### The groups

The fixer writes an import block as one parenthesised declaration, the groups in this order, sorted by path within each group and separated by a blank line:

| Group     | What is in it                                 |
|-----------|-----------------------------------------------|
| `std`     | a path whose first segment holds no dot       |
| `blanked` | an import written `_` for its side effect     |
| `general` | a third party dependency                      |
| `company` | a path under a prefix `imports.company` names |
| `project` | a path under the module the tree builds       |
| `dotted`  | an import written `.`                         |

That order is the default, `std,blanked,general,company,project,dotted`. `imports.order` in `.splint.yml` changes it, and a group the list leaves out follows the ones it names; the fixer drops none.

The fixer takes off an alias repeating the last segment of the path, because the path already says it. A path ending in a major version gets one, because the path does not: `github.com/go-pg/pg/v9` becomes `pg "github.com/go-pg/pg/v9"`, and `gopkg.in/yaml.v3` needs none because the segment already reads `yaml`. A path that implies no name gets none: `example.com/v2` without the version reads `example.com`, which no import can take as its name. An alias spelling the version stays as well: `v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"` reaches a package that declares `v4`, and taking the alias off would rename it `signer`. An alias somebody chose stays, in the group its path belongs to.

Two import declarations in one file merge into one. A comment above an import and a comment beside it both survive the rewrite.

### Resolving a name

`model.User` in a file that imports no model is the ambiguous case: a global index answers with whichever model it indexed first. A tree where `/service1` and `/service2` each hold one gets the wrong import half the time.

Resolution here is source relative. The walk starts at the directory holding the name and goes up, stopping at the module the writing package belongs to. From `service2/storage`, `model` is `service2/model`. From `service1/handler` the same spelling is `service1/model`.

The fixer consults four sources, in this order, and uses the first source that places the name:

| Source   | Meaning                                                           |
|----------|-------------------------------------------------------------------|
| `alias`  | an entry in `imports.aliases` of `.splint.yml`                    |
| `local`  | a package of the tree, found by walking up from the directory     |
| `tree`   | a path some other file of the tree already imports under the name |
| `module` | a go.mod `require` entry whose last segment is the name           |

`tree` places a dependency with no module cache read and no network request: one file spelling out `github.com/stretchr/testify/assert` teaches every other file in the tree what `assert` means. `alias` names what the tree cannot place by itself. The fixer checks it first.

A name two paths answer to stays unresolved. A formatter guessing between them writes the wrong import half the time. The fixer reports the file under `imports/unresolved` and leaves it untouched.

An import path of the tree's own module that no package of the tree answers to is a package that moved. A move keeps the directory name, and the longest run of trailing segments one package shares with the path places it: after `folder` moves to `internal/folder`, `example.com/app/folder` is `example.com/app/internal/folder` and the fixer writes it. A rename that kept the package clause is placed by that name alone, where one package of the module writes it. Two packages answering place nothing. Neither does a path a `require` answers for, nor one holding a segment the go tool reads no package from: `testdata`, or one opening on `_` or a dot.

### What it leaves alone

- It does not write `go.mod`. Removing the last import of a dependency leaves its `require` line in place until `go mod tidy` takes it out.
- It does not touch a file that holds the `Code generated ... DO NOT EDIT.` marker.
- It leaves the `import "C"` of a cgo file in place. The comment above the import holds the C source cgo compiles. That comment counts as the preamble only while it stays directly above that import. The fixer pins that one declaration in place and formats every other block in the file as usual.
- It leaves a file holding a `//line` directive untouched. The directive rebases the line numbers the compiler reports from that point on, and moving a physical line of such a file breaks every position the compiler reports after it. These files are machine output, from goyacc and its like.
- It leaves a file behind a build constraint this build does not meet untouched. Linux skips a `//go:build windows` file. The fixer skips it there too.
- Outside the import declaration, the doc comments the comment policy names, and gofmt's formatting, it leaves the file alone.
- It keeps an import whose name it does not know. Code reaches `github.com/goccy/go-yaml` as `yaml`, and the last segment of the path is not a Go identifier, which makes the name a guess. An import removed on a wrong guess leaves a file that fails to build; one kept on a wrong guess costs one line.
- It does not add an import of the package the file is part of. A file writing `package whitebox` reaches `whitebox.Bar` by a name it already has. Importing it would be a cycle. A file writing `package whitebox_test` is a separate package and has to import the one it tests, so that one gets the import.
- It does not lose a line. A comment above an import, beside it, or belonging to no import at all comes back in the rewritten block. The line endings of the file and its lack of a trailing newline come back too.

Before writing anything, the fixer checks that the lines up for replacement hold an import declaration. The range comes from a parse. The check stops a misread range from reaching the file.

### Configuration

Two files. They belong to different people.

| File                                                | Holds                            | Written by                                             |
|-----------------------------------------------------|----------------------------------|--------------------------------------------------------|
| `.splint.yml` beside `go.mod`                       | the rules splint holds a tree to | its authors, by hand or `splint config`, and committed |
| `splint.yml` under the user configuration directory | the run count on this machine    | `splint fix`                                           |

`.splint.yml` is at the root of the tree and holds every house rule the command reads: imports and their pollution thresholds, `filecheck` allowances, `pairing` exemptions, `godoc` brevity, markdown wrapping, the `integration` switch, `importpolicy` allow and deny lists, and the comment policy. A tree with no such file gets the defaults. A file stating one section keeps the defaults of the rest. `splint config` writes this file from a terminal. The sections and keys are the same either way.

```yaml
imports:
  order: [std, blanked, general, company, project, dotted]
  company:
    - github.com/titpetric/
  project: github.com/titpetric/tools/splint  # defaults to the module path
  set-alias: true
  aliases:
    clone: github.com/huandu/go-clone
  pollution:
    per-package: 2
    file-share: 0.5
    include-tests: true
    ignore: [golang.org/x, github.com/spf13/pflag]  # the default
filecheck:
  max-lines: 400                  # the default; zero turns the rule off
  allow:                          # the first entry covering a file applies
    - path: parser/*.go
      max-lines: 1500
pairing:
  allow:                          # packages whose files need no test beside them
    - stdlib/go/bindings
godoc:
  brevity: false                  # cap every doc comment at one prose line
markdown:
  soft-wraps: false               # keep the line breaks inside a paragraph
integration:
  enabled: false                  # off by default
  tag: integration                # the default
  storage: []                     # default: any path ending in /storage or /store
  depth: 3                        # the default
importpolicy:
  allow:
    - gopkg.in/yaml.v3
  deny:
    - prefix: github.com/pkg/errors
      replacement: errors
comments:
  exported: godoc                 # godoc | none | markdown
  unexported: keep                # keep | one-line | delete
  test-files: keep                # keep | none
  tests: false                    # cover Test, Benchmark, Fuzz and Example
```

`comments` states the house rule for doc comments. The linter and `splint fix` both read it. The linter answers an absent key with `godoc` for exported comments and `keep` for unexported ones, and `splint fix` leaves that category alone: a tree with no `comments` section rewrites no comment. `exported: godoc` opens a comment on the symbol, ends it in punctuation and caps it at one prose line. With `exported: godoc`, `godoc.brevity: true` sets the same cap. `exported: none` allows no comment. The linter reports a package doc and an import comment under the same rule, and the fixer deletes every ordinary comment while keeping build constraints, `//go:` directives, `//line`, `//export` and a cgo preamble. `exported: markdown` reports a comment that is not canonical markdown and never rewrites it. `unexported: one-line` keeps a function comment's prose up to the first line that ends in punctuation and deletes the rest. `delete` removes the comment. `keep` reports nothing. `test-files: none` deletes every ordinary comment in a test file, keeping build constraints, directives and a cgo preamble; `keep` is the default. `tests: true` brings Test, Benchmark, Fuzz and Example functions under the exported policy. The default leaves them outside the policy.

The file states rules. What a run counted stays on the machine, in `splint.yml` under the directory the operating system keeps a user's configuration in, which is `~/.config/splint.yml` on Linux:

```yaml
imports:
  fixed: 0
```

`imports.fixed` is how many times a `.go` file has had its import block rewritten, across every run this user has made against any tree. The counter is outside the tree: a tree's own file states what its authors decided and commit. A counter records what one person's runs have done. Keeping it in the tree would leave every run that rewrote a file with a dirty repository and every branch holding a different number.

`splint fix` adds to the counter and writes the file back through its node tree, and a comment written beside one survives it. A run that rewrote no file leaves the counter file unchanged.

## Output

The reader decides what splint writes.

A terminal is a person. They get what each linter found, and then the findings:

```
98 issues from 12 linters.
╭───────────┬───────┬──────┬──────┬───────┬──────────────╮
│ Linter    │ Error │ Warn │ Info │ Total │ Rules        │
├───────────┼───────┼──────┼──────┼───────┼──────────────┤
│ func-args │       │ 1    │      │ 1     │ order 1      │
│ pairing   │       │ 31   │      │ 31    │ unpaired 31  │
│ coverage  │       │ 64   │      │ 64    │ uncovered 64 │
│ filecheck │       │ 1    │      │ 1     │ long 1       │
│ modcheck  │       │      │ 1    │ 1     │ thin 1       │
╰───────────┴───────┴──────┴──────┴───────┴──────────────╯
godoc, imports, func-returns, grouping, wraphandler, visibility, selfcontained found nothing.

WARN: db/connect.go: pairing/unpaired: connect.go has no connect_test.go beside it
WARN: db/connect.go:19: coverage/uncovered: Connect - exported symbol has no test named TestConnect
```

A tree of any size answers with more findings than a screen holds. The report opens with which linter is talking and about what. `ERROR` prints in red, `WARN` in amber and `INFO` in teal, the position in teal, the rule in grey and the symbol in violet; the message stays in the default colour, because a reader stops on that line. A linter that ran with zero findings gets its name listed under the table.

Anything else is a program, and the program that reads a log is GitHub Actions. It gets one [workflow command](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands) per finding, and each command puts its finding on the file and the line of a pull request review:

```
::warning file=db/connect.go,line=19,title=coverage/uncovered::Connect - exported symbol has no test named TestConnect
::error file=go.mod,title=modcheck/replace::example.com/two - go.mod replaces example.com/two with ../local/two
::notice file=go.mod,title=modcheck/thin::github.com/lib/pq - github.com/lib/pq is reached from one file through one symbol
```

`ERROR` is an `::error`, `WARN` a `::warning` and every lower severity a `::notice`, the three levels GitHub has. A rule reporting a block of lines sets `Position.EndLine` and the command sends `endLine`, and the annotation spans the whole block, from the line it opens on to `endLine`. The message escapes `%`, CR and LF, and a property escapes those and `:` and `,`, the same as `@actions/core`.

A log line becomes an annotation through a workflow command, or where a [problem matcher](https://github.com/actions/toolkit/blob/main/docs/problem-matchers.md) matches a compiler shaped line. GitHub shows ten warnings and ten errors per step and fifty annotations per job and drops the rest silently. A gate reads the exit code.

`--json` writes the findings as data, the same run with the rendering skipped, and `--yaml` writes the same thing in the format a document uses. One data model serves both: every field holds a json and a yaml tag naming the same key. A severity is a text marshaller, which both encoders read. Either one prints the word.

```json
{
  "Issues": [
    {
      "Linter": "godoc",
      "Rule": "missing",
      "Severity": "WARN",
      "Position": { "Package": "model", "File": "model/trace.go", "Line": 7 },
      "Symbol": "Trace",
      "Message": "exported symbol lacks a godoc comment"
    }
  ],
  "Linters": ["godoc", "pairing"]
}
```

`--stats` writes tables, because what it writes is numbers. A terminal gets them drawn and anything else gets them as markdown, padded the way `mdox fmt` pads one so the next documentation build leaves a document holding one untouched. `--stats --json` and `--stats --yaml` write what each linter measured: the metrics, keyed by package or by file, and the tables it would have drawn.

## The two parsers

A program constructs either one with `New(splint.Options)` and both return a `*model.DocumentRoot`. An import picks which one a program uses.

|                              | `astparser`                    | `simpleparser`               |
|------------------------------|--------------------------------|------------------------------|
| Reads through                | `go/ast` and `x/tools`         | bytes                        |
| Exact                        | yes, the toolchain resolves it | to the margin measured below |
| Source that does not compile | depends on the toolchain       | reads it regardless          |
| Default                      | yes                            | on request                   |

`simpleparser` finds a declaration by where it starts and where it ends. gofmt puts every top level declaration at column zero, and the brace or paren that closes one at column zero as well. The scanner finds a function's extent from those two lines. That extent, taken verbatim, is the source the model records.

The model holds plain Go values and leaves syntax trees to the parsers. A parser that reads bytes fills it as fully as one that builds a tree.

### Speed

`atkins bench` times both parsers by running the command over every project, which measures what a caller of the command experiences; a benchmark inside the process measures something else.

```
project           files  astparser     simple    ratio
cli                   6      131ms        5ms    25.5x
oida                132      671ms       38ms    17.7x
atkins              276     2.523s      112ms    22.5x
phpscript           319     5.573s      138ms    40.5x
total                      18.999s      697ms    27.3x
```

Sixteen repositories, 1,843 Go files; the `total` row above holds the time for each parser. The ratio rises with the size of the tree. The ast parser resolves a package against everything it imports; a line scan does not.

The timing runs one linter. `modcheck` queries the module proxy about every dependency, a round trip per module that takes longer than either parser.

### Profile

`atkins profile` takes ten seconds of parsing with a cpu and a memory profile and prints the top of both. What it reported, in the order of what each cost:

| Fixed                                                                          | Cost                         |
|--------------------------------------------------------------------------------|------------------------------|
| Counting the branch keywords with one pass over the line per keyword           | 24% of cpu                   |
| The build constraint splitting the whole file to read a line from its header   | 10% of allocations           |
| `StringSet.Map` compiling its version regexp once per import                   | 7% of allocations            |
| `strip` copying every line out and back, and most lines have nothing to blank  | 12% of allocations           |
| The line facts held as four parallel slices                                    | one allocation per file each |
| Joining every signature into a new string, and most are one line already       | not measured separately      |
| `declaredNames` parsing every signature to read the name off the front of it   | not measured separately      |
| `selectors` returning a slice per line of every body, and the caller kept none | not measured separately      |

Together, on the same tree with the same output:

| Measure     | Before       | After        |
|-------------|--------------|--------------|
| time        | 76ms         | 45ms         |
| memory      | 22.1MB       | 15.3MB       |
| allocations | 225 thousand | 140 thousand |

### Parity

`atkins parity` runs both parsers over sixteen repositories and compares what they produced for the same tree, value by value, with the ast parser as the reference.

The comparison walks the encoded documents value by value over every key either side holds: a key only one of them has is a difference, and the walk covers a key added to the model later with no edit here. The harness keys the declaration lists on the symbol before the walk. One extra declaration counts as one difference, and the declarations after it line up.

```
total: 270807 values compared, 1677 differ (0.6193%)
  Funcs[].Complexity.Cognitive   1563  gocognit weights a branch by how deeply it nests
  Vars[].Source                     6  unexplained
      ./server/model Vars[setting.go.byteUnits].Source: // byteUnits are the suffixes [...]
  ...
unexplained: 101 of 270807 values, 0.0373%, budget 0.1000%
```

Cognitive complexity accounts for 1563 of the 1677: `gocognit` weights a branch by how deeply it nests in the syntax tree. A line scan has no tree to read the nesting from. What remains is 101 values in 270,807. The harness asserts that as a budget: a change that pushes it higher fails the test. Each difference prints an example.

Three differences are representational, and the harness accounts for them without counting them:

- **Column alignment.** The ast parser renders a declaration through `go/printer`, which writes the padding that lines up a run of struct fields as tabs. The file on disk holds what gofmt wrote, which is spaces. The harness collapses the padding inside a line before comparing the two.
- **The globals and the references.** The ast parser resolves a name against the type-checked scope and the line scanner decides from what the file declares and what the body binds, and the two part company on a few percent of the names. A reader of either field resolves the names against what the package declares. The count leaves both out.
- **Inline struct types.** For a field whose type spells out a struct, `go/printer` renders it on one side and the scanner reads it off the file on the other. The layout differs and the type matches. Whitespace collapses before the comparison.

## Packages

| Package                 | What                                                                                                 |
|-------------------------|------------------------------------------------------------------------------------------------------|
| `model/`                | the schema, and the linter interfaces over it. No third party imports                                |
| `parsers/analyzer/`     | the `go/ast` parser                                                                                  |
| `parsers/simpleparser/` | the parser that reads bytes                                                                          |
| `parsers/testfacts/`    | fills the test facts (`Literals`) on parsed declarations                                             |
| `gomod/`                | reads a go.mod and a go.sum into the model, and catalogues what they require                         |
| `modproxy/`             | queries the Go module proxy for what a dependency weighs, its age and what it requires               |
| `model/loader/`         | reads a document back from `.json` or `.yml`                                                         |
| `coverprofile/`         | folds a Go coverage profile into a parsed document                                                   |
| `refindex/`             | the reverse lookup: which declarations reach a symbol, read off the references                       |
| `filescope/`            | what a file needs from the rest of its package, and whether it needs nothing                         |
| `comments/`             | the comment policy, prose budget and canonical markdown check                                        |
| `mdfmt/`                | formats markdown and its fenced Go code                                                              |
| `yamlprose/`            | extracts prose comments and values from YAML                                                         |
| `pathmatch/`            | matches file paths against the patterns `filecheck.allow` uses                                       |
| `commands/configcmd/`   | the terminal setup screen for `.splint.yml`                                                          |
| `commands/coverage/`    | renders the coverage a document holds as tables, or through a template                               |
| `commands/diff/`        | compares two documents: the exported API and the go.mod behind it                                    |
| `commands/docs/`        | renders a document as an API reference: markdown, spec, imports, plantuml, config or one symbol      |
| `commands/fix/`         | rewrites Go source to the house import, package-clause and comment rules                              |
| `commands/sizes/`       | reports file sizes, directory totals and a size histogram, as JSON or d2                              |
| `commands/test/`        | selects and runs the Go tests a working-tree change reaches                                           |
| `linters/`              | the registry, one subpackage per linter                                                              |
| `importfmt/`            | the house rule for an import block, as a function of the imports alone                               |
| `resolve/`              | what package a bare name refers to, from the directory that holds it                                 |
| `config/`               | reads the tree's `.splint.yml`, and keeps the run counter under the user configuration directory     |
| `schema/`               | renders a document as a JSON Schema                                                                  |
| `report/`               | the findings: the issues, sorted and counted                                                         |
| `render/`               | how it looks: the issue line, drawn tables, markdown                                                 |
| `internal/atomicfile/`  | writes a file through a unique temporary and rename                                                   |
| `pkg/splint/`           | Options and the Parser interface, what a program constructs the parsers from                         |
| `tests/`                | the parity harness and the benchmark                                                                 |

The dependency runs one way. `model` imports only the standard library; `pkg/splint` imports `model`; the parsers import both; each linter imports `model` and the shared analysis packages it needs, never another linter; the command at the module root imports everything. The root is `package main` and the install line is one segment shorter.

`report` holds the findings and `render` holds how they look, and a wrong output means opening one package. The drawn tables are worktree's, ported into this module: worktree draws them in `package main`, and splint keeps its dependencies to libraries.

## The model

`model.DocumentRoot` holds what one parse produces: the packages it found and the modules they belong to. Every field holds a `json` and a `yaml` tag naming the same key. The two encodings describe the same document and `loader` reads either.

The JSON keys are the Go field names. `loader` reads a document back whether it opens on the root object or is a bare list of packages. Documents written before the root existed still load.

The model leaves marshalling to encoding/json and the yaml package. It adds utilities over the data: `DeclarationList.Exported`, `Definition.Merge`, `StringSet.Add`, `Declaration.Position`.

### The imports of a file

`Definition.Imports` is a `StringSet` of import literals keyed by filename. A read returns it sorted, the parse drops an alias equal to the last segment of the path, and the set records no line. A rule about what a file imports reads it; a rule about how the file writes them cannot.

`model.File` holds the second view. `ImportDecls` is the declarations as the file writes them, in order, each with its lines, and each spec with its alias, its doc comment, the comment beside it, and whether a blank line separates it from the spec before it. `ImportDecl.Line` and `EndLine` are the lines a rewrite replaces.

`File.Uses` is every identifier the file writes before a dot, sorted. It over-collects: a local variable, a parameter and a receiver are all in it, and `t` from `t.Run` is a use. Over-collecting keeps an import the file may not need. Under-collecting removes one it needs and breaks the build.

`File.Package` is the name in the file's own package clause, which can differ from the name of the package the model records the file under. A directory holds one package and up to two test scopes, and the external one declares `<name>_test`; the two are one definition in the model and only the clause tells a file of one from a file of the other.

The parsers fill both only when `splint.Options.IncludeImports` holds true. The command sets it on every run; the parity harness leaves it off and compares the same document as before.

## Writing a linter

A linter keeps its own result type and implements two methods on the slice of them. The framework ranges over that slice in place and materialises only the `model.Issue` view of each. A rule holding twenty fields per finding stays in place while the framework walks it.

```go
package mine

const Name = "mine"

type Result struct {
	Rule     string
	Symbol   string
	Position model.Position
	Message  string
	// whatever else this rule has to say
}

func (r Result) Issue() model.Issue { ... }

type Results struct {
	findings []Result
	packages map[string]*Metric   // what it counted, per package
}

func (r Results) Linter() string                 { return Name }
func (r Results) Len() int                       { return len(r.findings) }
func (r Results) All() iter.Seq[model.Issue]     { ... }
func (r Results) Metrics() model.LintMetrics     { ... }
func (r Results) Statistics() []model.Statistics { ... }

type Linter struct{}

func New() *Linter        { return &Linter{} }
func (l *Linter) Name() string { return Name }

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	var results Results
	for _, def := range root.Packages {
		// ...
	}
	return results, nil
}
```

Add it to `linters.All()` and it runs. A linter reads the document alone: the document holds everything it needs, and the same rule runs over a tree either parser read and over one loaded from a file.

A linter does not read `Declaration.Source` either. A rule is a question about the model, and a rule that has to read the text is a field the model is missing: add the field to the parsers, both of them, and read that. The source is in the document for consumers that are not linters, a browser or an analysis that walks branches, and `splint ./...` does not keep it.

An issue holds an `slog.Level` for its severity, a position that reads `package: file.go:line`, the linter and rule it came from, and an `Attrs` map for anything else the rule has to say. The map is what keeps the schema from growing a field per rule.

`Statistics` is one table: labels, rows, and two options for the line above and the line below.

```go
model.NewStatistics(
	[]string{"Package", "Exported", "Documented"},
	rows,
	model.HeaderText("Documentation of every exported symbol, by package."),
	model.FooterText("14 of 18 exported symbols documented, 77.8%, 4 issues."),
)
```

A linter that measures nothing returns the zero `LintMetrics` and no tables. The renderer leaves it out; no empty box appears under a heading.

## The fixture

`testdata/` is a separate module holding code written to fail every check: a file with no test beside it, an exported symbol with no doc, a handler with no wrapper, symbols in files not named for them, two files reaching different modules as `model`, a blank import outside main.go, a file whose every symbol reaches the file beside it, a function taking `(time.Duration, string)` and one returning `(error, *User)`.

Every parser skips `testdata`, `vendor`, `node_modules` and anything opening on a dot or an underscore. A run reads the fixture when pointed at it:

```shell
splint -C testdata ./...
splint --stats -C testdata ./...
```

A walk always reads its root, and `-C testdata` reads the fixture.

### The formatter fixture

`linters/imports/testdata/` is the second one, made of three trees:

| Directory | What it holds                                                         |
|-----------|-----------------------------------------------------------------------|
| `input/`  | a module written the way people write source no formatter has touched |
| `golden/` | the same module as the formatter should leave it                      |
| `output/` | what `atkins fix` writes, for reading a change by eye. Gitignored     |

`input/` states each claim about the fixer as source. `main.go` writes two import declarations and an alias that repeats its path. `service1/handler` and `service2/storage` both reach `model.` with no import, and each has to resolve to its own service. `client/client_test.go` reaches `assert.`, and `client/client.go` writing the path out places it. `comments.go` holds a comment above an import and one beside it, and `dangle/` a comment belonging to no import at all. `goyaml.go` imports `github.com/goccy/go-yaml` and writes `yaml`, a name that differs from the last segment of its path. `odd/` writes its blocks in shapes gofmt rewrites: an indented closing paren, a block on one line, and an empty block. `whitebox/` and `blackbox/` are the two ways to test a package, and only one of them may import the package it tests. `generated.go` and `cgo/` have to come out unchanged. `broken/broken.go` reaches a name no source can place.

`TestFixGolden` copies `input/` into a temporary directory, runs the fixer over it with both parsers, and reports every file that does not come out the way `golden/` says. `TestFixIsIdempotent` runs it over `golden/` and asserts that it writes nothing.

```shell
atkins fix   # copy input to output, fix it, and diff it against golden
```

The job ends on that diff. A change to the formatter shows up as a diff before anyone moves `golden/` to match it.

### The corpus

A fixture holds the cases somebody thought of. The module cache holds the ones nobody did: every dependency this machine has ever downloaded, written by people who never heard of this formatter.

`TestCorpusDoesNotCorruptSource` reads modules out of `GOMODCACHE`, works out what the fixer would write in each, and applies it in memory. The test writes nothing to the cache. It then checks each rewritten file against the source it came from on three things:

- it still parses
- every declaration other than an import prints exactly as it did before; a rewrite that deleted a function or truncated a file fails here
- the name the file reaches each import by stays the same, and a path appears or vanishes only where the plan said it would

The sorting keys come from each module's own `go.mod`, and the test formats every module under its own project prefix.

```shell
go test ./tests/ -run TestCorpus                      # 300 modules
SPLINT_CORPUS=0 go test ./tests/ -run TestCorpus      # every module in the cache
```

## The linters

Sixteen of them, every one a set of rules over the parsed document.

| Name            | What it reports                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | What it measures                                                                                                                                            |
|-----------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `godoc`         | an exported symbol with no doc comment, one that does not open on the symbol it documents, one that does not end in punctuation, one long enough to say the symbol does too much, and a function whose comment runs to more prose lines than the function has exits, counting each `return`, each `panic`, `os.Exit` and `log.Fatal` call, and a body that runs off its end, with at least one; a blank line and an indented example weigh nothing. Intent goes on the type, and long prose in the package's `doc.go`, which the exit count exempts. The linter skips a generated file, whose comments are the generator's to write, and the `main` and test packages, which no consumer reads, unless `comments.tests` covers the test functions. The `comments` section selects the style: `godoc`, `none` or `markdown`; without the section the linter reads `godoc` and the fixer rewrites nothing. An unexported function answers to `comments.unexported`: `keep` reports nothing, `one-line` reports a comment past one prose line, `delete` reports any comment. `comments.test-files: none` reports a doc comment in a test file. `doc.go` is exempt | documented against exported, per package                                                                                                                    |
| `imports`       | seven rules, listed below: a name meaning two things, a block not written to the house rule, an import nothing reaches, a name nothing can place, an import of a package the tree has moved, a dependency that has spread, and a package clause naming another package                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | import names and collisions, files formatted, unused and unresolved, per package; and how far every external dependency has reached                         |
| `func-args`     | a two argument function whose arguments read in an order a caller has to look up: a context that is not first, a duration that is not last, two parameters of the same type, an interface after a struct                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | funcs considered against passing                                                                                                                            |
| `func-returns`  | a function returning an error or a bool before the value it qualifies                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | funcs considered against passing                                                                                                                            |
| `pairing`       | a file with no test named after it, and a test with no file named after it. A `doc.go` that declares nothing holds prose and needs no test                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | files, tests, paired and standalone, per package                                                                                                            |
| `deprecated`    | a reference to a symbol whose doc comment opens a paragraph `Deprecated:`, reported at the line of each use, with the reason the comment states                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | references to deprecated symbols, per file                                                                                                                  |
| `coverage`      | an exported symbol with no test named for it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | covered against exported, and the constructors, per package                                                                                                 |
| `grouping`      | an exported symbol in a file not named for it, unless the file compiles by itself                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | symbols passing and symbols left to their own file, per package                                                                                             |
| `wraphandler`   | an exported HTTP handler with no unexported function behind it; only a server can call it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | handlers wrapped, per package                                                                                                                               |
| `filecheck`     | a file longer than its line allowance                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | line counts and their spread, **per file**                                                                                                                  |
| `visibility`    | no issues                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | exported against internal, and the share of a package its private half occupies                                                                             |
| `selfcontained` | no issues                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | what a file needs from the rest of its package: symbols, types and funcs reaching nothing outside the file they are in, and the share that do, **per file** |
| `modcheck`      | five module rules, listed below                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | every dependency: size, reach, files, packages, symbols used, kind; and every version go.sum records                                                        |
| `integration`   | four rules, listed below: a test crossing a process boundary outside the build tag, and a tagged file, or one named for the tag, that breaks the naming. Off until a tree opts in                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | test functions, the ones crossing, and the files behind the tag, per package                                                                                |
| `importpolicy`  | an import the tree's deny list refuses, with the replacement to use instead. `gopkg.in` is denied by default: `yaml.v2` and `yaml.v3` name `github.com/goccy/go-yaml`, and `check.v1` names `github.com/stretchr/testify`. An allow list in `.splint.yml` carves a path out of it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | imports denied, per file                                                                                                                                    |
| `prose`         | four rules, listed below: a construction the tree writes far more often than the Go standard library does, a measure of sentence shape running above it, a comment a configuration file writes below its top level, and a semicolon joining two sentences. Reads doc comments, markdown and YAML together                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | how far a comment block and a sentence run, how often a clause attaches a reason, against the same figures for the baseline                                 |

`func-args` considers a function taking exactly two arguments. The order of one pair is unambiguous; for three or more the expected order is a heuristic sort.

`pairing` reads the two directions at different weights. A file pairs with `foo_test.go` or `foo_integration_test.go`, either or both, behind the integration tag or without it; the tag follows `integration.tag`. `unpaired`, a file with no test beside it, is a WARN. The rule excuses it when a test elsewhere references every exported symbol of the file, and it excuses a `main` package, which the binary's own tests cover. `orphan`, a test with no file beside it, is an ERROR: `foo_test.go` names `foo.go`. A directory holding only the first is a rename or a deletion that stopped halfway. `orphan` excuses a directory whose package name contains `test`, because `fstest`, `httptest` and a repository's own `tests` hold test helpers; the rule strips the `_test` suffix every external test scope adds before reading the name. It also excuses a directory with a `test` or `tests` segment in its path, the place a tree keeps the black box suites that name no file: every file in such a package is a test. The rule reads the path as segments, and `attestation/` gets no excuse.

`grouping` leaves a self-contained file alone: one whose declarations reach only what the file itself declares compiles alone. The file moves as one unit, and where a symbol goes within the file concerns that file alone. `filescope` answers that question for this linter and for `selfcontained`, which measures the same reach per file. The table counts the symbols left alone under Own file.

`visibility` and `selfcontained` report no issues at all, which the interface allows: an empty report and a table. They report the counts and judge nothing. A parser keeps most of its symbols private and a data model exports most of what it declares, and a package written as one unit across many files is as legitimate as one split into many.

## deprecated

`deprecated` reports every reference to a symbol whose doc comment holds a paragraph starting `Deprecated:`, at the line the reference is written on, with the reason the comment states. The mark is the one `go doc` and every editor read, on a type, a const, a var or a func.

```go
// RunReply is AnswerThread under the name the MCP hook called.
//
// Deprecated: a prompt's final message is its answer. Use AnswerThread.
func (b *Board) RunReply(...) (*model.Note, error) { return b.AnswerThread(...) }
```

The reference index records a reference against the declaration it reaches, not the line it sits on. The linter reads each reaching file again with the AST and reports every selector or identifier on its own line. The declaration itself is not a use. A method reached through a value of its receiver's type is a use of that method, and a name that the file declares itself is not a use of the exported one.

The rule is an ERROR. The fix is the removal the deprecation promised: delete the symbol when the report is empty. A tree that has not started the phase-out yet holds the errors from the first run. The report is the worklist, file and line for each call site.

```shell
splint --linters deprecated ./...
```

:::error file=feature/note/board_source.go,line=118,title=deprecated/use::RunReply - uses deprecated RunReply: a prompt's final message is its answer. Use AnswerThread.

A declaration in a test package is not marked, because no consumer reads it; a use in a test of the package itself still reports.

## imports

Seven rules. Six of them are about one file's imports or package clause; the seventh is about how far a dependency has reached.

| Rule         | Severity | Fixable | What it reports                                                                                                                               |
|--------------|----------|---------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `collision`  | WARN     | no      | two files of one package reaching different modules under the same short name, which compiles and reads as though they agree                  |
| `format`     | ERROR    | yes     | an import block that is not the one the house rule describes: the wrong order, more than one declaration, an import to add or one to take out |
| `unused`     | ERROR    | yes     | an import no name in the file reaches                                                                                                         |
| `unresolved` | ERROR    | no      | a name the file reaches that nothing can place, or that two paths answer to                                                                   |
| `moved`      | ERROR    | yes     | an import path of the tree's own module that no package of the tree answers to, where one package answers to the name from another path       |
| `package`    | ERROR    | yes     | a package clause that names another package than the directory does                                                                           |
| `pollution`  | WARN     | no      | an external dependency reaching more of the tree than one place                                                                               |

A fixable finding holds a `fix` attribute whose value is `splint fix`, and `splint fix ./...` clears every one of them. `unresolved` has no fix: the fixer has no import to write.

`unused` and `unresolved` read different sets. Each errs on the side that keeps the build working. `File.Uses` over-collects. The fixer keeps every import it names. `Declaration.References` and `Declaration.Globals` exclude locals, parameters and the names the file declares, and a name they report is unbound. The parsers collect references on function bodies, and `unresolved` stays silent on a package reached only from a struct field; the compiler catches that one.

### Pollution

One file is the clean reading. A dependency reached from one file through one name is one place to change when someone replaces it, and one place a reader has to understand to learn what the tree took on.

The rule counts a package of the tree and never reports it. A package structure exists so every consumer under a model package can import it, and a rule that called that pollution would be a rule against writing one. The rule skips the standard library too.

The rule reports an external dependency when two or more files of one directory import it, or when it reaches half the files of the tree. `per-package`, `file-share` and `include-tests` under `imports.pollution` in `.splint.yml` move those, and a zero turns either rule off.

The count is per directory: a package and its test half count together. The rule reports a package whose two test files both reach `testify/assert`. Set `include-tests: false` for a tree where that reads as noise.

`imports.pollution.ignore` lists the dependencies the rule never reports, as import path prefixes. An entry covers the path it names and every path below it, matched on whole segments: `golang.org/x` covers `golang.org/x/sync/errgroup`, `golang.org/x/term` and `golang.org/x/crypto/ssh`, and leaves `golang.org/xx` alone. A trailing slash reads the same as none. The default list holds two entries:

| Entry                    | Why the rule leaves it alone                                                |
|--------------------------|-----------------------------------------------------------------------------|
| `golang.org/x`           | the Go project's own modules, kept beside the standard library              |
| `github.com/spf13/pflag` | the flag package of a command, which every file declaring its flags imports |

A list in `.splint.yml` replaces the default. A tree that keeps the defaults and ignores one more module states all three. An empty list clears it and the rule checks every dependency again:

```yaml
imports:
  pollution:
    ignore: []                                  # check every dependency
```

```yaml
imports:
  pollution:
    ignore:                                     # the defaults and one of our own
      - golang.org/x
      - github.com/spf13/pflag
      - github.com/titpetric/cli
```

A `pollution` section that does not name `ignore` keeps the default list.

`modcheck` counts files, packages and symbols per dependency as well. The two measure different things: modcheck measures what a dependency costs to take on, and `pollution` measures how far one import path has spread.

## importpolicy

`importpolicy` reports an import the tree's deny list refuses, and names the path to use instead. `gopkg.in` is the host the list starts with: it serves a module the Go versioning rule cannot name, it writes the major version onto the name's own segment (`gopkg.in/yaml.v3` is imported as `yaml`), and the packages it serves live in repositories the module graph reads without a special case. A tree importing from it keeps a name the tooling has to special-case, which splint holds in `model` and `importfmt` and would rather not.

The finding names the replacement when there is one: `gopkg.in/yaml.v2` and `gopkg.in/yaml.v3` read as `github.com/goccy/go-yaml`, and `gopkg.in/check.v1` as `github.com/stretchr/testify`. Any other path below the host still reports, with no substitute. An entry covers the path it names and everything below it. An entry for `gopkg.in/yaml.v3` does not cover `gopkg.in/yaml.v30`. The host entry behind it still does.

A tree states both lists in `.splint.yml`. The linter reads `allow` first and carves a path out of the deny list. A tree keeps the one dependency it cannot drop while refusing the host around it. `deny` adds to the defaults.

```yaml
importpolicy:
  allow:
    - gopkg.in/yaml.v3
  deny:
    - prefix: github.com/pkg/errors
      replacement: errors
```

The rule is a WARN: it discourages the import, and `splint fix` writes nothing for it.

```shell
splint --linters importpolicy ./...
```

:::warning file=config/config.go,title=importpolicy/denied::gopkg.in/yaml.v3 - gopkg.in/yaml.v3 is on the deny list: import github.com/goccy/go-yaml instead

## Diff

`splint diff` compares two documents: the exported API of every package, and the go.mod behind it. [worktree](https://github.com/titpetric/tools/tree/main/worktree) reads it for its release verdicts, and the JSON field names are a contract.

```shell
splint --linters none --output old.json -C /path/to/v1 ./...
splint --linters none --output new.json ./...
splint diff --old old.json --new new.json
splint diff --old old.json --new new.json --json
```

The diff keys a symbol by import path, receiver and name. It finds the symbol across revisions in any file it moved to, and a move between files reports as unchanged. It compares a signature with its parameter names stripped, because renaming a parameter leaves every caller unchanged.

Breaking is a removed or changed exported symbol, or a field moved on an exported type; an added symbol is not, an added struct field is not, and an added interface method is, because every implementation is now short one. `--include-unexported` compares the unexported declarations and the internal packages too, reported but never breaking, and a go.mod change is never breaking either. `--include-indirect` keeps the indirect requirements in the go.mod comparison.

The rendering is one line per moved symbol under `-`, `~` and `+` markers, the fields that moved, the go.mod changes, and a summary line; `-v` adds what each symbol reads as, and `--json` writes the result as data.

## modcheck

`modcheck` is the linter that reaches outside the document. A size, a publication date and the requirements of a released version are properties of the artifact. They come from the Go module proxy. The linter requests metadata alone: the size is the `Content-Length` of a `HEAD` on the module zip, the version dates are one small JSON document each. The requirements are the `.mod` file of that version. A machine with no network reports the columns that come out of the document and leaves the rest blank.

### The size cache

A module version is immutable, and what it weighs stays true. The linter keeps the sizes in `~/.cache/splint/sizes.yml`, under the cache directory the machine names, and writes the file once after its last query, one write per run:

```yaml
github.com/a-h/templ:
    size: 1961490
    versions:
        v0.3.1020: 1961490
```

`size` is the mean of the versions below it. The linter answers with that for a version the file does not hold. A module is much the same size from one release to the next. An answer within a few percent of the truth saves a round trip.

The linter writes the file beside itself and renames it over the old one, and reads the new file back before the rename: a cache that fails to parse stays unwritten, and the old file stays in place.

`--offline` queries nobody. The sizes come from the cache alone, and the columns only the proxy can fill, the reach of a dependency and how far behind it lags, stay blank; the run never reports them as zero. One run fills the cache and every run after it can be offline.

```
splint --linters modcheck -stats ./...             # 3.1s cold, 1.8s with the sizes cached
splint --linters modcheck -stats --offline ./...   # 0.6s, asks nobody
```

### The rules

| Rule      | Severity | Reports                                                                                                         |
|-----------|----------|-----------------------------------------------------------------------------------------------------------------|
| `replace` | error    | a replace directive: the build resolves to a module other than the one go.mod requires                          |
| `unused`  | warn     | a required module no file imports                                                                               |
| `majors`  | warn     | two majors of one module required together, which link both and whose types do not meet each other's interfaces |
| `thin`    | info     | a dependency reached from one file through one symbol, and not imported for its side effect anywhere            |
| `blank`   | warn     | a blank import in a library file, outside package main and the tests                                            |

A blank import runs the package's init and reaches no symbol. Which packages the binary links decides what it does: a driver registers itself with `database/sql`, `net/http/pprof` mounts handlers on the default mux. A program decides that for itself. A test binary does too. Every file of package main and every test file may hold one. A library holding one decides it for every consumer, which the rule reports; the finding names the file holding the import, and the other four rules name the go.mod.

```
::warning file=server/handler.go,title=modcheck/blank::example.com/drivers - example.com/drivers is imported for its side effect from handler.go, which wires no binary: what a program links is decided by the program
```

The rule skips two: a package belonging to the tree under read, and `embed`. Where a project puts its own registrations is its own arrangement, and the compiler requires a blank `embed` to embed into a string or a byte slice.

### What a dependency costs

Size is one column. The others are how far the dependency reaches into the tree and how much of the build list it brings with it. Four rows of one run over etl:

| Import                    | Version | Size     | Deps | Total    | Files | Pkgs | Symbols | Kind   | Behind |
|---------------------------|---------|----------|------|----------|-------|------|---------|--------|--------|
| github.com/expr-lang/expr | v1.17.8 | 2.0 MB   | 0    | 2.0 MB   | 1     | 1    | 2       | direct |        |
| github.com/go-bridget/mig | v0.6.1  | 107.9 KB | 30   | 57.8 MB  | 4     | 4    | 2       | direct |        |
| github.com/jmoiron/sqlx   | v1.4.0  | 64.6 KB  | 3    | 449.0 KB | 12    | 8    | 2       | direct |        |
| modernc.org/sqlite        | v1.57.0 | 22.7 MB  | 13   | 54.4 MB  | 3     | 3    | 0       | direct |        |

What each column counts:

| Column    | What it counts                                              |
|-----------|-------------------------------------------------------------|
| `Size`    | the module zip, from the proxy                              |
| `Deps`    | modules of this build the dependency requires, transitively |
| `Total`   | `Size` plus the size of those modules                       |
| `Files`   | files importing the module                                  |
| `Pkgs`    | packages those files belong to                              |
| `Symbols` | distinct symbols reached through it                         |

The walk behind `Deps` and `Total` covers the modules this build takes on. A module required by a dependency and resolved away by this build does not count. A module two dependencies both require counts for both: each row holds what that one dependency brings. The rows do not divide the total between them.

Code reaches a symbol by name or as a type, and both count. A call in a body names it as a selector, and a struct field, a parameter, a result or a var's type names it as a type; a package whose whole use of a module is a `*pdo.PDO` field that every method drives its queries through reaches it as surely as a caller does. `Files` counts files: one file reaching two packages of one module is one file, one place to change when the module goes.

A file importing a dependency for its side effect imports it for what it registers, the way code imports a database driver. A caller cannot inline a registration, and `thin` skips a dependency with a blank import anywhere in the tree.

### What go.sum records

go.sum holds a hash for every version the module graph offered, beyond the one version per module the build selected. The toolchain downloads a version whose source go.sum hashes; for a version go.sum records by its go.mod alone, the toolchain read that go.mod for its `require` lines and passed the version over. Where go.sum records more than one version of a module, `--stats` prints a second table.

| Module                      | Versions | Linked               | Size     | Overhead |
|-----------------------------|----------|----------------------|----------|----------|
| github.com/stretchr/testify | 4        | v1.12.1              | 203.6 KB | -        |
| modernc.org/gc              | 2        | v2 v2.6.5, v3 v3.1.5 | 518.2 KB | 65.8 KB  |

```
9 modules recorded at more than one version, 1 linked more than once, 65.8 KB of it linked twice or more.
```

The two majors of a module are one row: they are two module paths and one library, and a build requiring both downloads both. `Versions` counts every version go.sum records of any of them, `Linked` names the ones with a hash of their source, `Size` adds those up, and `Overhead` is every linked copy past the largest.

## integration

An integration test crosses a process boundary: it execs a process (sh, git, ssh, docker, a fake script, the test binary itself), queries a database (sqlite, even `:memory:` or a shared in-memory database), or opens a network listener or dials one (`httptest.NewServer`, `net.Listen`, a real HTTP call). Everything else is a unit test: in-process code, fakes behind interfaces, `httptest.NewRecorder` with a handler's `ServeHTTP`, file IO under `t.TempDir`.

The house rule keeps the two apart. An integration test goes in a `<name>_integration_test.go` file opening on `//go:build integration`. `go test ./...` runs the unit tests alone and in seconds. `go test -tags integration ./...` runs the rest on demand.

| Rule       | Severity | What it reports                                                                                 |
|------------|----------|-------------------------------------------------------------------------------------------------|
| `boundary` | WARN     | a test function of a file outside the tag that crosses the boundary, and the reason it does     |
| `filename` | ERROR    | a test file behind the tag not named `_integration_test.go`                                     |
| `tag`      | ERROR    | a file named `_integration_test.go` that a plain build still compiles                           |
| `testmain` | ERROR    | a `TestMain` that reaches a database, which makes every test of its package an integration test |

`boundary` reads what a test reaches, as the model records it:

- a call to `exec.Command`, `os.StartProcess`, `syscall.Exec`, `net.Listen` or `net.Dial` and their kin, `httptest.NewServer` and `NewTLSServer`, `http.ListenAndServe` and `http.Get`, `sql.Open`
- a call into a SQL driver: modernc sqlite, mattn go-sqlite3, pgx, lib/pq, the MySQL driver, sqlx
- a call to a `New*`, `Open*` or `Must*` of a storage package: a path `integration.storage` lists, or any path ending in `/storage` or `/store` when the list is empty
- a string literal holding `:memory:` or `mode=memory`
- a call to any function of the module that does any of these, directly or down a chain of calls: a helper of the test files, the package under test, or any other package of the tree, through package functions, constructors and methods on concrete types

The linter works out once per document which functions of the module cross, a breadth-first pass from the ones that cross themselves out to their callers. The chain a finding names is the shortest one. The message names the chain and the fix: `TestRun calls main.run → app.New → storage.Open, which opens a database through sql.Open; move it to run_integration_test.go with //go:build integration`. The `reason` attribute holds the reason alone.

The rule guesses, and the guess errs two ways. A fake named like a real thing reads as crossing. So does a call whose crossing hides behind a branch the test never takes. A chain longer than `integration.depth` calls, 3 by default, reads as clean. A call through an interface or a func value names no function; the linter stops there, and a crossing reached that way reads as clean. Over task-ui at d0125db, measured against each test run alone under strace, the rule finds 628 of 633 crossing tests with 6 false findings: 99.1% precision, 99.2% recall.

The ast parser records the calls of every function, resolved by the type checker, under `Declaration.Calls`. The simple parser resolves no types: it follows the package functions a body names through its imports and the package level names it reaches, which misses a method called on a value.

A plain build leaves a tagged file out of the package. The parse records its name and its constraint under `Definition.Excluded`, the set `filename` reads. It reads the file itself into `DocumentRoot.Tagged`, and `Declaration.Literals` holds the string literals of every declaration in a test file. `pairing` and `coverage` read the tests behind the tag along with the rest: a file whose test is in `store_integration_test.go` has its test.

The linter stays off in a tree that never split its tests, where every test it has would be a finding. `--linters integration` runs it anyway, and `.splint.yml` turns it on for good:

```yaml
integration:
  enabled: true
  tag: integration                          # the default
  storage:                                  # default: any path ending in /storage or /store
    - github.com/titpetric/task-ui/storage
  depth: 3                                  # the default: the longest chain of calls a finding follows
```

Any package may hold integration tests.

`testmain` reads the `TestMain` of every test package, in a file of the build or behind the tag. It follows that the way `boundary` follows a test, counting a database alone: `sql.Open`, a SQL driver, a storage constructor, a `:memory:` literal. `TestMain` runs before every test of the package. When it opens a database each test needs one. The package is then an integration package: `TestMain calls testutil.open → storage.Open, which opens a database through sql.Open: every test of api needs a database; move them behind //go:build integration, or name the package e2e or *test*`. The rule excuses a package named for such tests, `e2e` or a name holding `test`, such as `skillstest`. The name read is the one the package declares, with the `_test` suffix of a test package taken off. The external tests of `store`, package `store_test`, read as `store` and get no excuse.

## prose

A prose linter is a list of banned phrases, and a list catches only what somebody thought to name. The deeper fault is that a writer told "not that" writes around it: ban a word and the next draft holds a synonym. No step along the way tests whether the sentence states what the code does.

So this rule holds no list. It compares the writing of the tree against the Go standard library and reports what the tree leans on.

| Rule        | Severity | What it reports                                                                      |
|-------------|----------|--------------------------------------------------------------------------------------|
| `shape`     | WARN     | one construction the tree writes far more often per word than the baseline does      |
| `density`   | WARN     | one measure of sentence shape running half again above the baseline, and by how much |
| `placement` | WARN     | one comment a configuration file writes below its top level                          |
| `semicolon` | WARN     | one semicolon in running text, which joins two sentences                             |

It reads doc comments, markdown paragraphs and YAML prose together: a sentence in a README, a sentence over a function and a `desc` field in an atkins.yml answer to the same rule. A fence, a table and a heading are not sentences and stay out. A copyright header, a `//go:` directive and a generated file stay out too. The parse walks for the prose only when a run selects this linter.

### YAML

A configuration file holds writing nobody has linted: a comment explaining a decision, and a `desc`, `help`, `summary` or `purpose` field somebody reads in a help page or a report.

The reader walks the YAML tree through `goccy/go-yaml` with `parser.ParseComments`. The file's own shape then decides what a comment attaches to, and a quoted value holding a `#` stays a value. No schema reaches it: a key is a key, and atkins is not special. A contiguous run of `#` lines is one block and a bare `#` ends it, the way a blank line ends a markdown paragraph. A block scalar joins its lines.

A YAML file holds far more data than prose. A value has to earn its place. The test is structural: the value runs to three words or more, no word holds the punctuation of a path, a flag, a glob or a variable, and at least one word belongs to the closed class. The last question does the work. A sentence holds a preposition or an article, and `go install ./cmd/splint` holds neither.

```
atkins.yml:1  "is what" runs 7 times, 3009x the baseline's rate.
atkins.yml:5  "and the" runs 4 times, 59x the baseline's rate.
```

The first is a comment and the second a `desc`.

### Placement

A YAML file documents its own keys through their names. One line above a top-level key names the block. A nested key, a list item and a value have that key above them for context and take no comment of their own, and the argument for one belongs in the document beside the file, where it is read and revised as a document.

`placement` reports a comment the walk reached below the top level, and names how deep:

```
atkins.yml:20  a comment 1 level into the tree; one line above a top-level key is the whole budget, and a nested key, a list item and a value take none. Put the prose in the document beside the file
```

The rule is structural and measures against no corpus: the standard library holds no configuration file. It reports whether a baseline loaded, which is the one rule here a machine with no Go toolchain still gets.

### Semicolons

A semicolon welds two sentences into one line. The report names the shorter of two rewrites: cut words until one sentence remains, or end the first and start the next.

```
docs/guide.md:12  a semicolon joins two sentences. Condense them into one, or end the first and start the next.
```

A fence, an indented block and a code span hold code, and their semicolons do not count. The scanner drops the first two, and the rule blanks the third before it looks. The rule is structural and measures against no corpus, like `placement`.

### The shapes

Every word outside the closed class becomes `X` before the count. Two trees are about different things, and counting their words plain reports their nouns: compilers in one, editors in the next. Masked, "the frame holds a value" and "the panel holds a draft" are one shape, and what remains to compare is the syntax.

The ranking takes Dunning's log-likelihood and not the ratio. Six uses in twenty thousand words against one in two million reads as six hundred times the rate, and the small sample accounts for most of it; ranked on the ratio the report opens with noise. The score weighs the gap against the prose behind it. A hundred uses at ten times the rate then outrank a handful at six hundred. The ratio still prints, for a reader.

A finding names the shape, the count, the margin, and the first place the shape turned up:

```
linters/prose/counts.go:35  "is what" runs 12 times, 521x the baseline's rate.
```

### The densities

A banned phrase has a synonym. A sentence of thirty words has no synonym of ten. The length and clause measures are the half no rewrite dodges:

| Measure                           | What it answers                                |
|-----------------------------------|------------------------------------------------|
| median words per comment block    | how far a comment runs for one symbol          |
| median and p90 words per sentence | how far a sentence runs                        |
| subordinators per 1000 words      | how often a clause attaches a reason           |
| share of blocks stacking two      | how often a block explains its own explanation |

A subordinator is `because`, `since`, `so`, `which`, `where`, `while`, `although`, `though`, `unless`, `until`, `whereas`, `whose` or `whom`. A condition is not one: "if n is negative" and "when the context ends" state a contract, and an API comment exists to state one.

The lengths compare doc comments alone, since the baseline is doc comments. A markdown paragraph runs as long as the thought behind it and the standard library holds no paragraph to judge that against. The shapes read the markdown too, because a shape's rate is per word.

### The baseline

Two million words of comments by a team that writes Go for a living. A construction they write freely belongs to the language, and a rule against it bans Go. One they never write belongs to the writer.

The second direction is the useful one: a rule measured against the standard library before anyone writes it cannot be about taste.

The run resolves `go env GOROOT` and passes the path to the linter, which measures it once and keeps the counts in `splint-prose.json` beside `splint.yml` in the user configuration directory. The first run costs about twenty seconds and the rest are instant. A machine with no Go toolchain has no baseline. The rule reports nothing there while every other linter runs on.

Both severities are warnings. A density above the baseline is a tendency, never a defect, and a build that failed on one would be failing on prose the Go team itself sometimes writes.

### What it does not reach

Whether a comment is true, and whether it says anything at all. A comment asserting a cause the code does not have measures exactly like one that is right. So does a comment defining a word where it should state what the function does. A measure reaches past neither. A reader still has to read; this says where to look.

## selfcontained

A declaration is extractable when it reaches only the imports of the file holding it and what that file declares beside it: everything in its build is in one place, the condition `go build one_file.go` requires. One that reaches a name declared in another file of the package is not: that file cannot move without the other one.

The measure reads `Declaration.Globals`: the names a declaration reached, as a parse recorded them, that its own file neither declares nor binds. A name the package declares in another file is a reach. A name the package does not declare at all is a local the parse did not see bound, counting as nothing. That is the fuzz in the measure, and the reason the two parsers report slightly different figures: over oida they report 170 and 168 coupled symbols of 496.

The measure skips a package of one file, along with generated files. Test files count apart in a separate column, because a test reaches what it tests and counting the two together reports every package as more coupled than the truth.

```
| Package                                       | Files | Types | Types(s) | Funcs | Funcs(s) | Coupling | Tests  |
|-----------------------------------------------|-------|-------|----------|-------|----------|----------|--------|
| github.com/titpetric/tools/splint/gomod        | 3     | 1     | 1        | 13    | 12       | 7.1%     | 11.8%  |
| github.com/titpetric/tools/splint/model        | 25    | 26    | 14       | 75    | 50       | 34.9%    | 94.4%  |
| github.com/titpetric/tools/splint/schema       | 5     | 3     | 3        | 24    | 13       | 40.7%    | 0.0%   |
| github.com/titpetric/tools/splint/simpleparser | 14    | 9     | 9        | 112   | 68       | 35.8%    | 100.0% |

23 packages of two or more files, 117 files, 740 symbols, 217 reaching another file, 29.3%.
```

`Types(s)` and `Funcs(s)` are the ones that reach only their own file. `Coupling` is the share of every symbol of the package, vars and consts included, that reaches another file. A package of one type used everywhere beside it reads high.

The second table is the one to act on: the files reaching furthest into the rest of their package, ranked by count. A file of two symbols, both coupled, ranks below a file with more coupled symbols.

```
| File                              | Symbols | Coupled | Coupling | Test |
|-----------------------------------|---------|---------|----------|------|
| linters/funcargs/funcargs_test.go | 13      | 13      | 100.0%   | yes  |
| schema/converter.go               | 9       | 9       | 100.0%   |      |
| simpleparser/scan.go              | 12      | 9       | 75.0%    |      |
| linters/modcheck/result.go        | 18      | 8       | 44.4%    |      |
```

## Statistics

Every linter reports what it measured as well as what it found, because a check that counts what it looked at has the count in hand by the time it settles what to report. `--stats` prints the measurements alone, one table per linter, a blank line apart, each with a line above saying what it holds and a line below summarising it. What `godoc` measured over the fixture:

Documentation of every exported symbol, by package.

| Package                     | Exported | Documented | Share  | Missing | Format | Verbose | Outweighs |
|-----------------------------|----------|------------|--------|---------|--------|---------|-----------|
| example.com/fixture         | 5        | 2          | 40.0%  | 1       | 2      | 0       | 0         |
| example.com/fixture/handler | 2        | 2          | 100.0% | 0       | 0      | 0       | 0         |

14 of 18 exported symbols documented, 77.8%, 4 issues.

A linter picks its own columns. The numbers behind them are `model.LintMetrics`, keyed by package or by file, holding the linter's own metric type: `filecheck` measures files and everything else measures packages.

## Coverage

`--append-coverage=FILE` reads a Go coverage profile, the file `go test -coverprofile` writes, and folds what it says into the document the parse produced:

```bash
go test -count=1 -cover -coverpkg=./... -coverprofile=pkg.cov ./...
splint --save --append-coverage=pkg.cov ./...
```

The fold fills `model.Complexity.Coverage` on every function and method, from the profile blocks that fall inside the file and the line range the parse recorded for it, and on every package, over the declarations in it. Both weigh by statement, the same as `go tool cover -func` reports: covered statements over total statements. A declaration with no statements reports 0, matching the cover tool.

At the same time, a package gets the complexity of its declarations added up. This fold fills `model.Package.Complexity`, and a report printing coverage beside complexity reads both off the same struct.

The flag belongs to a parse. `--input` reads a document a previous run extracted. The command refuses the two together; it never silently does one of them.

The package figure weights every function by the statements behind it. A package of one long uncovered function and ten short covered ones reads low.

`splint coverage` renders what the fold added: one markdown row per covered function with its cognitive complexity beside the coverage, and one per package with the lines added up. `-v` keeps the uncovered functions in, `--json` writes the rows as data, and `--template` renders a text/template with both tables, `.Functions` and `.Packages`.

```bash
go test -count=1 -cover -coverpkg=./... -coverprofile=pkg.cov ./...
splint coverage --append-coverage=pkg.cov ./... > docs/testing-coverage.md
splint coverage --input splint.json --template docs/testing-coverage.md.tpl
```

The report reads the same two fields from either source: a parse with the profile folded in, or `--input` naming a document written with one.

## Sizes

`splint sizes` reports what the document weighs: every file with its byte size, the per directory totals, and a histogram over the files in powers of two:

| Histogram bucket | Size   |
|------------------|--------|
| smallest         | 1 KB   |
| largest          | 256 KB |

The output is JSON, in the shape `go-ddd-stats` wrote, and a consumer storing these payloads reads old and new rows the same way.

```shell
splint sizes ./...
splint sizes --input splint.json
splint sizes --render d2 ./... | d2 --layout elk - docs/assets/size.svg
```

`--render d2` writes the histogram as a d2 source document, one rectangle per non-empty bucket; the size diagram in a README renders from it.

The command counts every file the document holds, in every scope. A document written with `--include-tests` holds the test files, which the command counts.

## Test

`splint test` starts only the tests a change reaches. It compares the working tree with `HEAD`, or the revision `--base` names, keeps the functions whose signature or body moved, and maps each to the tests that exercise it:

```shell
splint test ./...                       # what the working tree changed
splint test --base origin/main ./...    # what a branch changed, against main
splint test --split ./pkg               # one go test invocation per test
splint test ./... -count=1 -timeout 2m  # flags after the pattern go to go test
```

A changed test runs itself. A changed benchmark runs itself under `-benchtime 10s`. A changed function runs `Test<Func>`, and a method on type `T` runs every `Test<T>*`; a test that reaches the function through a helper of its own package runs too, and a test in another package runs when its file imports the changed package and writes the name. When no test names or calls a changed function, the run starts the tests of its package, which is the narrow answer left.

A type's fields and a doc comment are not changes here: `go build` judges the type, and a comment changes no behaviour. The run is quiet: it writes one `PASS TestName` or `FAIL TestName` line per test it started, and the output of a failing `go test` behind a `FAIL` line. `--list` writes what would run and runs nothing, and `-v` says which functions changed and which command ran. A flag splint does not know is forwarded to every `go test` invocation, and `--` forwards the rest of the command line unchanged.

Coverage is collected for every `go test` invocation and merged into the scan. The run then prints a table with one row per changed symbol: its mode (`direct` or `indirect`), the covered and measured lines, and the coverage percentage. Internal symbols are marked indirect; for an internal method, the functions on its receiver that call it are followed and their tests run as indirect. Below the table are the statistics: how many tests ran over how many the tree holds, and the share of changed lines covered.

## Schemas

`--schema` writes the types of a tree as a JSON Schema draft-07 document and lints nothing. It reads a source tree or a document already written for one:

```shell
splint --schema ./... > schema.json
splint --schema --input model.json > schema.json
splint --schema --strip-prefix example.com/ ./...
```

The schema covers every package of the tree. It qualifies a type name two packages both declare with the package: a schema has one namespace, and each `Config` type needs a distinct one. An interface and a test package describe no shape. The schema leaves them out.

## Docs

`splint docs` renders the tree as an API reference and lints nothing. The reference is the package godoc, every exported type, const and var behind a `<details>` fold, the signature of every exported function, then the godoc examples printed whole from the test package declaring them. The reference prints no function bodies.

```shell
splint docs ./... > docs/api.md
splint docs --input splint.json > docs/api.md
splint docs --render puml ./... | plantuml -tsvg -pipe > docs/structure.svg
splint docs --render imports ./... | plantuml -tsvg -pipe > docs/imports.svg
splint docs --split --out docs/api --strip-prefix github.com/titpetric ./...
```

A parse for the documentation keeps the sources with or without a flag requesting them, the way `--schema` does. `splint docs -C ./migrate .` is the whole of a documentation job. It leaves no document on disk. `--render` picks the rendering: markdown is the default, `spec` is the declared symbols alone, `imports` and `puml` are plantuml diagrams of what the packages reach, `config` is a configuration reference, and `json` is the document itself. `--split` writes one markdown file per package under `--out` with a README listing them, named after the import path with `--strip-prefix` taken off the front. `--hide` leaves named types out of the puml diagram and `--model` draws the data model alone.

### The configuration reference

`--root` opens the docs on one type and renders them as a configuration reference: each type under its own heading, each field as a bold line naming its json name and its type, then the field doc as the paragraph under it. A field whose type the package declares links to that type's section. A reader then walks a nested configuration from the root; the root type prints first and the types it reaches follow in reach order. `--title` sets the root type's heading.

```shell
splint docs --root Config --title "# Configuration" -C ./server/config . > docs/config.md
```

A `bool` reads as `boolean` and an `interface{}` as `any`, because the reference describes a document and leaves out the Go that decodes it. The reference describes a type with no fields by its underlying type, linked where that is a declared type.

## Development

`atkins` formats, tests and installs the command, then runs the installed `splint ./...` over this tree without gating on it. `atkins fix` regenerates the formatter fixture, `atkins parity` prints how far the two parsers are apart, value by value, `atkins bench` how far apart they are in time, and `atkins corpus` runs the fixer over every module in the module cache.

`SPLINT_WORKSPACE` points the harness at the checkout directory of the projects it reads. The harness skips a project that is missing and reads the ones the machine has.
