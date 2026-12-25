---
title: tusk antigravity
---

## tusk antigravity

Install and inspect the Antigravity plugin for this workspace

### Synopsis

Manage the Antigravity plugin tusk ships for this workspace.

The plugin lives at <workspace>/.agents/plugins/tusk/, where Antigravity
discovers and enables it automatically for sessions inside the workspace.
It carries four things:

  * The tusk MCP server (mcp_config.json running "tusk mcp"), so the agent
    has the tusk_* tools.
  * The vault skill (skills/vault/SKILL.md) with workflows for querying,
    tracing path refs and updating notes.
  * A SessionStart hook that injects the vault orientation and [context]
    digest at session startup.
  * PostToolUse and PreInvocation hooks that remind the agent after it edits
    a file when vault pages name that file (edge types with paths = true).
    Each file is mentioned once per conversation.

Run "tusk antigravity install" once per workspace (or "tusk init --antigravity"),
and again after upgrading tusk to refresh the plugin.

### Options

```
  -h, --help[=true|false]   help for antigravity
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk](tusk.md)	 - Local-first memory for agents: index a markdown + HTML vault into a graph
* [tusk antigravity context](tusk_antigravity_context.md)	 - Print the context block the Antigravity plugin injects at session start
* [tusk antigravity install](tusk_antigravity_install.md)	 - Install the Antigravity plugin into this workspace
* [tusk antigravity refs](tusk_antigravity_refs.md)	 - Print the reminder the Antigravity plugin injects after an edit
* [tusk antigravity status](tusk_antigravity_status.md)	 - Report the Antigravity plugin installed in this workspace
* [tusk antigravity uninstall](tusk_antigravity_uninstall.md)	 - Remove the Antigravity plugin from this workspace

