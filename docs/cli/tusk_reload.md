---
title: tusk reload
---

## tusk reload

Hot-reload the manifest (tusk.toml) without restarting the daemon

### Synopsis

Validate and reload the manifest (tusk.toml) while any running daemon
processes converge to the new schema. Unlike "tusk reset" (which drops the
index), reload re-reads and validates tusk.toml in place, atomically swaps
the in-memory schema, and optionally triggers a reindex to re-validate
already-indexed content against the new schema.

A reload is non-interactive and non-destructive: the file watcher continues
to ignore tusk.toml (reload is explicit-only), and all running daemons
converge via the manifest-epoch sentinel (no need to restart).

By default no local reindex runs — a running daemon converges via the
manifest-epoch sentinel and owns the reindex. Pass --reindex to run a
synchronous reindex pass in this process (for the no-daemon scenario).

Changed [embeddings] document settings (model, num-ctx, document-prefix,
document-header, chunk sizes, sub-unit-context, sub-unit-properties) are
applied either way: reload records them
and queues every note for re-embedding, which a running daemon's drainer
then does under the new settings ("embed_settings_requeued" in the output).

Validation matches boot semantics: a TOML parse/structural error or
behavior-engine build failure aborts the reload (exit non-zero, no epoch
bump); dangling aliases, invalid [context] entries and invalid [rule]
declarations are dropped and reported as warnings while the swap still
proceeds.

```
tusk reload [flags]
```

### Examples

```
  # Reload the manifest; daemon handles reindex if running
  tusk reload

  # Reload and synchronously reindex (for no-daemon scenarios)
  tusk reload --reindex
```

### Options

```
  -h, --help[=true|false]      help for reload
      --reindex[=true|false]   synchronously reindex after reloading the manifest
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk](tusk.md)	 - Local-first memory for agents: index a markdown + HTML vault into a graph

