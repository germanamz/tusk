---
title: tusk antigravity context
---

## tusk antigravity context

Print the context block the Antigravity plugin injects at session start

### Synopsis

Print the block the plugin injects on SessionStart: a short orientation
(the vault's declared node types with counts, edge types, each alias with its
description or the command it runs, index state), then the [context] digest
("tusk context") when tusk.toml declares one.

The block stays within [context] max-bytes (default 16384). Over budget, it
drops alias sections first, then recent nodes, then pinned nodes, a whole node
at a time, and says so in its last line. The orientation is never cut.

It never fails a session: outside a workspace it prints nothing, a broken
tusk.toml prints a one-line notice, and a missing index prints the
orientation alone. It always exits 0.

```
tusk antigravity context [flags]
```

### Examples

```
  # Preview what an Antigravity session sees at startup
  tusk antigravity context

  # Preview with a tighter budget
  tusk antigravity context --max-bytes 4096
```

### Options

```
  -h, --help[=true|false]   help for context
      --max-bytes int       override the block's byte budget ([context] max-bytes, default 16384)
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk antigravity](tusk_antigravity.md)	 - Install and inspect the Antigravity plugin for this workspace

