# AGENTS.md

This file is the shared entry point for coding agents working in this repository. Keep project instructions here and reusable workflows in `.agents/skills/`.

## Project

Tusk indexes a local vault of Markdown and HTML files as a typed, searchable graph. The files and `tusk.toml` are the source of truth. Git tracks history. The CLI and MCP server share the same engine and rebuildable index.

## Reference

- **Product & design principles:** `PRODUCT.md` — what Tusk is and why; read this first.
- **Usage:** `README.md` (landing page, quickstart, client setup), `docs/guide/` (workspaces, querying, rules and doctor, MCP) and `docs/cli/` (per-command CLI reference).
- **Package docs:** `docs/packages/*.md` — one file per `internal/*` package, describing public surface and intent.

## Working in this repository

This repository is itself a Tusk vault. When connected to it, prefer the warm `tusk_*` MCP tools for graph queries. Use `tusk_query` to find relevant package docs and `tusk_node_get` to read a result. Check the source and tests before changing behavior.

- For Go changes in `cmd/tusk/` or `internal/`, follow [clean-hex](.agents/skills/clean-hex/SKILL.md).
- For phased work, use [planning rules](.agents/skills/phase-planning-rules/SKILL.md), [continuity review](.agents/skills/phase-continuity-review/SKILL.md) and [post-implementation review](.agents/skills/phase-post-implementation-review/SKILL.md) at the corresponding stages.
- The Codex plugin ships its [vault skill](plugins/tusk/skills/vault/SKILL.md) to users of any vault. Keep repository development instructions in `.agents/skills/`.

## Commands

```bash
make build          # build ./bin/tusk
make test           # run unit tests
make test-race      # tests with race detector
make vet            # go vet
make lint           # golangci-lint run ./...
make fmt            # gofmt across the tree
make docs           # regenerate docs/cli/ and man/ from the cobra help text, and llms-full.txt
make codex-plugin-check   # install and exercise the plugin in a temporary vault
go run .agents/skills/clean-hex/check_boundaries.go  # check Go package boundaries
```

After editing a command's help text in `cmd/tusk/`, the README or a page in `docs/guide/`, run `make docs` and commit what it regenerates (`docs/cli/`, `man/` and `llms-full.txt`); a pre-push docs-drift check rejects the push otherwise. A new guide also needs a place in `llmsGuideOrder` (`cmd/tusk/docgen_llms.go`), in `llms.txt` and in the README's Documentation list.

## Style

See `STYLE.md` for the codebase naming and spacing conventions (rules 1–4 are linter-enforced).

## Commits

Conventional commits with scope: `feat(cli):`, `fix(index):`, `docs(spec):`, `chore(cleanup):`, etc.
