# Tusk CLI reference

This reference is generated from the Cobra help text in `cmd/tusk/`.
Edit the help strings, then run `make docs`.

- **[Workflows](workflows.md)** — multi-command recipes (bootstrap, ingest,
  query, MCP wiring, health checks).

## Commands

- [`tusk`](tusk.md) — Local-first memory for agents: index a markdown + HTML vault into a graph
  - [`tusk antigravity`](tusk_antigravity.md) — Install and inspect the Antigravity plugin for this workspace
    - [`tusk antigravity context`](tusk_antigravity_context.md) — Print the context block the Antigravity plugin injects at session start
    - [`tusk antigravity install`](tusk_antigravity_install.md) — Install the Antigravity plugin into this workspace
    - [`tusk antigravity refs`](tusk_antigravity_refs.md) — Print the reminder the Antigravity plugin injects after an edit
    - [`tusk antigravity status`](tusk_antigravity_status.md) — Report the Antigravity plugin installed in this workspace
    - [`tusk antigravity uninstall`](tusk_antigravity_uninstall.md) — Remove the Antigravity plugin from this workspace
  - [`tusk claude`](tusk_claude.md) — Install and inspect the Claude Code plugin for this workspace
    - [`tusk claude context`](tusk_claude_context.md) — Print the context block the Claude Code plugin adds to a session
    - [`tusk claude install`](tusk_claude_install.md) — Install the Claude Code plugin into this workspace
    - [`tusk claude refs`](tusk_claude_refs.md) — Print the reminder the Claude Code plugin adds after an edit
    - [`tusk claude status`](tusk_claude_status.md) — Report the Claude Code plugin installed in this workspace
    - [`tusk claude uninstall`](tusk_claude_uninstall.md) — Remove the Claude Code plugin from this workspace
  - [`tusk context`](tusk_context.md) — Compose a warm-context digest from the manifest [context] block
  - [`tusk doctor`](tusk_doctor.md) — Check workspace and index health; exits 1 when an error is present
  - [`tusk edge`](tusk_edge.md) — Manage edges between nodes (add, remove, list)
    - [`tusk edge add`](tusk_edge_add.md) — Add a typed edge from one node to another
    - [`tusk edge list`](tusk_edge_list.md) — List edges, optionally filtered by source, target, or kind
    - [`tusk edge remove`](tusk_edge_remove.md) — Remove a specific edge by source, kind, and target
  - [`tusk init`](tusk_init.md) — Initialize a Tusk workspace in the current directory
  - [`tusk mcp`](tusk_mcp.md) — Run the long-running MCP server (stdio or SSE)
  - [`tusk node`](tusk_node.md) — Manage individual nodes (create, get, render, list, modify, move, delete)
    - [`tusk node create`](tusk_node_create.md) — Create a new node file and index it
    - [`tusk node delete`](tusk_node_delete.md) — Delete a node file and remove it from the index
    - [`tusk node get`](tusk_node_get.md) — Print the source file (markdown or HTML) for a node by id
    - [`tusk node list`](tusk_node_list.md) — List nodes from the index, optionally filtering by expression
    - [`tusk node modify`](tusk_node_modify.md) — Modify a node's frontmatter properties
    - [`tusk node move`](tusk_node_move.md) — Atomically rename a node and rewrite all referring edges
    - [`tusk node render`](tusk_node_render.md) — Render a node's content as plain text (tags / markup stripped)
  - [`tusk pack`](tusk_pack.md) — Install and manage type packs
    - [`tusk pack add`](tusk_pack_add.md) — Copy a type pack's declarations into tusk.toml
  - [`tusk query`](tusk_query.md) — Run a structural, semantic, or hybrid query against the index
  - [`tusk reindex`](tusk_reindex.md) — Walk the workspace and bring the index up to date with disk
  - [`tusk reload`](tusk_reload.md) — Hot-reload the manifest (tusk.toml) without restarting the daemon
  - [`tusk reset`](tusk_reset.md) — Drop the local index and rebuild it from source files
  - [`tusk run`](tusk_run.md) — Run a manifest-declared alias by name
  - [`tusk status`](tusk_status.md) — Print a one-screen workspace summary
  - [`tusk update`](tusk_update.md) — Replace the running tusk binary with a published release
  - [`tusk watch`](tusk_watch.md) — Watch the workspace for external edits and keep the index in sync
  - [`tusk web`](tusk_web.md) — Serve the unified web app: 3D graph + reading views
