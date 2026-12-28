---
type: package
title: internal/antigravityplugin — the Antigravity plugin tusk installs
import-path: github.com/germanamz/tusk/internal/antigravityplugin
status: stable
---

# internal/antigravityplugin

Installs, inspects and removes the Antigravity plugin that `tusk antigravity install` writes, and handles the stdin/stdout hook payloads and per-conversation edit-reminder state that plugin uses. The plugin gives a session opened inside a vault four things: the tusk MCP server, the `vault` skill, a `SessionStart` orientation and `[context]` digest, and post-edit reminders listing vault pages that name an edited file.

## The plugin

It lives at `<workspace>/.agents/plugins/tusk/`. Antigravity discovers and enables workspace plugins under `.agents/plugins/` automatically for sessions started in the workspace or any subdirectory. The plugin has four files, rendered from the embedded `assets/`:

| Path | What it is |
| --- | --- |
| `plugin.json` | Native Antigravity plugin manifest: name `tusk`, display name, version and repository metadata. |
| `mcp_config.json` | Declares `mcpServers.tusk` running `<bin> mcp`. |
| `hooks.json` | Lifecycle hooks (`SessionStart`, `PostToolUse`, `PreInvocation`) invoking `<bin> antigravity hook …`. |
| `skills/vault/SKILL.md` | The `vault` skill teaching the `tusk_*` workflows for querying, path refs and editing. |

`<bin>` (default `tusk` on PATH) is written as a JSON string literal in `mcp_config.json`. Because Antigravity executes `hooks.json` commands with the plugin directory (`.agents/plugins/tusk/`) as their working directory, a workspace-relative `--bin` (such as `./bin/tusk`) is rebased to `../../../bin/tusk` inside `hooks.json` and POSIX-quoted when needed.

- **`SessionStart`** runs `<bin> antigravity hook session-start --plugin-version <version>` with a five-second timeout. It reads the camelCase protojson hook input on stdin, renders the shared vault orientation and `[context]` digest, and returns an `injectSteps` `systemMessage`. When the installed plugin version differs from the running binary, it warns on stderr and emits a user-only `metadata.user_markdown` notice.
- **`PostToolUse`** matches `edit_file|write_file|write_to_file|replace_file_content|multi_replace_file_content` and runs `<bin> antigravity hook post-tool-use` with a three-second timeout. Because Antigravity's `PostToolUse` cannot append context without overwriting the tool result, it always prints `{}` and records pending path-ref reminders in a per-conversation scratch file under `<artifactDirectoryPath>/scratch/.tusk-antigravity-refs.json` (protected by `gofrs/flock` and written atomically). Each workspace-relative path is reminded at most once per conversation, and failed tool calls are ignored.
- **`PreInvocation`** runs `<bin> antigravity hook pre-invocation` with a three-second timeout. When no scratch state file exists, it returns `{}` immediately without locking or opening the index. When `PostToolUse` queued reminders, it drains `pending` (keeping `reminded` intact) and injects them as one `systemMessage`.

## Public surface

- `Install(InstallOptions) (*Report, error)` writes the plugin to `<root>/.agents/plugins/tusk/`. Safe to re-run; returns `ErrForeignPlugin` when the folder's manifest is missing, unreadable or not named `tusk`, unless `Force` is set.
- `Uninstall(root) (*Report, error)` removes the plugin folder. Returns `ErrNotInstalled` or `ErrForeignPlugin`.
- `Status(root) (*StatusReport, error)` reports whether the plugin is installed or foreign, its version and binary, and whether `hooks.json` and `skills/vault/SKILL.md` are present.
- `DecodeHookInput(io.Reader) (HookInput, error)` and `ExtractEditedPath(HookInput) string` parse Antigravity's camelCase hook payloads.
- `SessionStartOutput(contextText, driftWarning string) InjectHookOutput` and `PreInvocationOutput(reminders []string) InjectHookOutput` format strict protojson responses.
- `RefStatePath(HookInput) string`, `RecordRefReminder(statePath, target, compute)` and `DrainRefReminders(statePath)` manage the deduplicated per-conversation reminder queue.
- `PluginDir(root)`, `PluginName`, `DefaultBin`.

## Callers

- `cmd/tusk/cmd_antigravity.go`: `tusk antigravity` (alias `agy`) with `install | uninstall | status | context | refs` and the hidden `hook session-start | post-tool-use | pre-invocation` handlers. Shares vault orientation, `[context]` digest composition and path-ref lookup with `cmd_claude.go` and `cmd_claude_refs.go`.
- `cmd/tusk/cmd_init.go`: `tusk init --antigravity`.

## Testing

Go unit tests in `install_test.go` and `hooks_test.go` cover installation, relative `--bin` rebasing, foreign-plugin guards, protojson hook encoding, deduplication and concurrent scratch-state locking under `-race`. `cmd/tusk/cmd_antigravity_test.go` covers the CLI verbs and full `PostToolUse` → `PreInvocation` flow. `make antigravity-plugin-check` installs the plugin into a scratch vault, runs `agy plugin validate --strict`, and exercises the `SessionStart` hook locally.
