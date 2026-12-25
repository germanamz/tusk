---
title: tusk antigravity install
---

## tusk antigravity install

Install the Antigravity plugin into this workspace

### Synopsis

Write the tusk Antigravity plugin to <workspace>/.agents/plugins/tusk/.

Antigravity auto-discovers plugins in .agents/plugins/ when a session opens in
the workspace or any subdirectory, so no extra approval file is needed.

Re-running install is safe: it rewrites the files it owns. It refuses an
.agents/plugins/tusk folder it did not write unless you pass --force.

The plugin runs the binary named by --bin, "tusk" on PATH by default. A
relative path resolves against the workspace root; hooks.json rebases it from
.agents/plugins/tusk automatically.

```
tusk antigravity install [flags]
```

### Examples

```
  # Install for this workspace
  tusk antigravity install

  # Point the plugin at a locally built binary
  tusk antigravity install --bin ./bin/tusk
```

### Options

```
      --bin string           tusk binary the plugin runs (default "tusk")
      --force[=true|false]   replace an .agents/plugins/tusk folder tusk did not write
  -h, --help[=true|false]    help for install
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk antigravity](tusk_antigravity.md)	 - Install and inspect the Antigravity plugin for this workspace

