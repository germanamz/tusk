---
title: tusk antigravity refs
---

## tusk antigravity refs

Print the reminder the Antigravity plugin injects after an edit

### Synopsis

Print the reminder the plugin injects after Antigravity edits a file: the
vault pages that name the file, or a directory above it, in inline code, a
link, or a frontmatter value, with the lines and sections they name it in.

Pages name paths through edge types that set paths = true in tusk.toml. The
path may be absolute or relative to the current directory (the --workspace
directory, when one is given); one outside the workspace prints nothing.

It always exits 0.

```
tusk antigravity refs <path> [flags]
```

### Examples

```
  # Preview the reminder an edit to this file would trigger
  tusk antigravity refs server/ledger/core/service.go
```

### Options

```
  -h, --help[=true|false]   help for refs
      --max int             list at most N pages (default 5)
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk antigravity](tusk_antigravity.md)	 - Install and inspect the Antigravity plugin for this workspace

