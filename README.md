# tools - A collection of Go development tools and libraries

### [worktree](worktree/)

A workspace overview tool for Go module and git workspaces. Displays module dependencies, git state, local changes, untracked files, and GitHub issues in a formatted table. Supports filtering by path or module name, verbose output, and can render PlantUML or D2 dependency diagrams.

![Worktree status](worktree/examples/worktree.png)

```
go install github.com/titpetric/tools/worktree@main
```

### [splint](splint/)

A data model of Go source, two parsers that fill it, and sixteen linters over the top. The model is a plain data package, and a linter written against it links the model alone. One parser reads through `go/ast`. The other reads bytes, runs about ten times quicker, and reads source that does not compile.

The linters cover file-test pairing, symbol-test coverage, symbol grouping by filename, HTTP handler wrappers, file size, visibility, godoc, import collisions and policy, argument and return order, module dependencies and their costs, integration test boundaries, deprecated symbols, prose, and what a file needs from the rest of its package.

```
go install github.com/titpetric/tools/splint@main
```

### [ruleslint](ruleslint/)

Checks a source tree against a rule file: the directory structure, the text every file must hold or must not hold, and linter commands.

```
go install github.com/titpetric/tools/ruleslint@main
```

### [puzzle](puzzle/)

A creative tool that visualizes a Go repository's package structure as a crossword puzzle rendered in the terminal. Supports default and matrix rendering styles.

![](puzzle/examples/go-fsck.png)

```
go install github.com/titpetric/tools/puzzle@main
```

### [semver](semver/)

A CLI tool that reads git tags from the local repository or `git ls-remote --tags` output from stdin, parses semver tags, and outputs the latest patch version for each minor release across the last two major versions as JSON.

```
go install github.com/titpetric/tools/semver@latest
```

## Development

Each module is an independent Go module. The root [atkins.yml](atkins.yml) defines:

- `atkins update` - Update Go version and dependencies across all modules
- `atkins list` - List all sub-module directories

## License

[MIT](LICENSE) - Copyright (c) 2025 Tit Petric
