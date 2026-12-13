# ruleslint

Check a source tree against the structure a rule file names.

## Rule file

`ruleslint` reads `.ruleslint.conf` from the tree root, or the file named on the command line. The tree checked is the directory that file is in.

```
ruleslint {
  name: TaskUI php app structure

  dir {
    modules
    theme
  }

  dir modules/{module} {
    dao/
    schema/*.up.sql

    api/*.php {
      require '@route'
      deny 'class '
    }

    modinfo.php {
      require 'new Task\Module'
    }

    index.php {
      require 'class mod_{module} {'
    }
  }

  **/*_test.go {
    require 'package *_test$'
  }

  linters {
    phpscript lint ./...
  }
}
```

A `dir <pattern>` block names the paths of a directory. A bare line is a path that must exist: a trailing `/` requires a directory, `*` stands for a run of characters, and `{name}` binds what it matched for the rules below it. A `?` prefix makes a path optional, and `...` takes the rest of the paths no line names. A path with a block under it takes `require '<text>'`, which every matched file holds, and `deny '<text>'`, which none holds; a `*` in the text matches any run on one line, and a final `$` matches the end of a line. A path block written directly under `ruleslint` matches from the tree root, and `**` in a path takes that directory and every directory under it. The commands of the `linters` block run in the tree root.

A `{name}` nothing binds checks the paths that match and requires none. A `?` before a dir pattern takes a directory that may be absent. The `dir` block with no pattern describes the tree root and checks the paths it names.

A `skip <pattern>` line in a path block takes matched paths out of it. The pattern is relative to the directory, takes the same wildcards, and names a file or a directory. A skipped directory takes everything under it. A skipped file takes no rule and counts as absent from the block: it does not satisfy a required path with no other match. The line inverts the block's match where its rules exclude some of the files it names.

```
  dir stdlib/ps/bindings {
    *.go {
      skip *_test.go
      require 'func init()'
    }
  }
```

## Use

```
go install github.com/titpetric/tools/ruleslint@main
```

Run `ruleslint` in the tree root to check `.ruleslint.conf`, or `ruleslint path/to/php.conf` to check the directory that file is in.

By default, a failing check reads `<rulefile>:<line>: <path>: <what failed>`, and the last line counts the checks of the run. `--json` writes one JSON object with `rule_file`, `name`, `checks` and `failed` instead. The report goes to stdout, and the linters write to stderr.

Exit 1 when a check failed, and 2 when the rule file does not parse.
