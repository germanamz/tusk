---
title: tusk init
---

## tusk init

Initialize a Tusk workspace in the current directory

### Synopsis

Initialize a Tusk workspace in the current directory, or in the directory
--workspace names.

Creates tusk.toml (the manifest declaring node types and edge types) with a
minimal default schema, bootstraps the SQLite index under .tusk/, and appends
a .tusk/ ignore stanza to .gitignore if one is present.

If the directory already holds markdown without a type: in its frontmatter,
init says how many such files it found, adds the vault pack and sets
[workspace] default-type = "note", so "tusk reindex" indexes them as notes
without editing them. --no-adopt skips this and leaves untyped files out of
the index.

With --claude it also installs the Claude Code plugin, as "tusk claude
install" does. With --antigravity it installs the Antigravity plugin, as
"tusk antigravity install" does.

Safe to run only once per directory: it refuses to overwrite an existing
tusk.toml. After init, edit tusk.toml to declare your node/edge types, then
add content with "tusk node create" or by writing markdown files directly
and running "tusk reindex".

```
tusk init [flags]
```

### Examples

```
  # Create a workspace named "my-brain" in the current directory
  tusk init --name my-brain

  # Create it in another folder without changing into it
  tusk init --name notes --workspace ~/notes

  # Index a folder of notes you already have
  cd ~/notes && tusk init --name notes && tusk reindex

  # Leave markdown without a type out of the index
  tusk init --name my-brain --no-adopt

  # Create it and set up Claude Code or Antigravity sessions for it
  tusk init --name my-brain --claude
  tusk init --name my-brain --antigravity

  # Verify the workspace is healthy
  tusk doctor
```

### Options

```
      --antigravity[=true|false]   also install the Antigravity plugin (see tusk antigravity install)
      --claude[=true|false]        also install the Claude Code plugin (see tusk claude install)
  -h, --help[=true|false]          help for init
      --name string                workspace name written into tusk.toml (default "my-brain")
      --no-adopt[=true|false]      leave markdown without a type: out of the index instead of indexing it as notes
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk](tusk.md)	 - Local-first memory for agents: index a markdown + HTML vault into a graph

