---
title: tusk pack add
---

## tusk pack add

Copy a type pack's declarations into tusk.toml

### Synopsis

Copy a type pack's declarations into tusk.toml: node types, edge types,
behaviors and doctor rules. A pack can't add a [check] command, because a
check is shell text.

The pack is a built-in name (kanban, tags, vault) or a URL. Built-in
packs are compiled into tusk, so adding one by name works offline and
matches this binary's version; pass a full URL (or a file:// URL) to
install a pack from elsewhere.

Idempotent for a given pack: re-running with the same pack is a no-op
unless --force is set, in which case any colliding sections in tusk.toml
are removed before the pack is appended.

```
tusk pack add <name-or-url> [flags]
```

### Examples

```
  # Add the kanban pack and verify the manifest is still valid
  tusk pack add kanban
  tusk doctor

  # Re-add a pack that already exists, replacing collisions
  tusk pack add kanban --force
```

### Options

```
      --force[=true|false]   remove colliding sections from tusk.toml before appending the pack
  -h, --help[=true|false]    help for add
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk pack](tusk_pack.md)	 - Install and manage type packs

