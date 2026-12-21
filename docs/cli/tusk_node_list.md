---
title: tusk node list
---

## tusk node list

List nodes from the index, optionally filtering by expression

### Synopsis

List nodes from the index, optionally filtering by expression.

The filter is a property and edge-traversal expression. Property
predicates use comparison operators — = and : (equal), != (not equal),
< <= > >= (ordering) — written directly after the key (e.g. status=open,
priority>=2); ranges use key=lo..hi. != and NOT also match a node without
the property; key=* means it has a value and key!=* that it is missing. A
list property takes ~= for one item (labels~=bug) and key=[a, b] for every
listed item, in any order. Ordering and range operators compare by the
property's declared type: int numerically, date/datetime chronologically,
enum by declared order (a value name or a 0-based index). A date or
datetime also takes a relative date: today, today-90d or today+2w (units
h, d, w, m for months, y), and now-48h for a datetime. path and id also take glob patterns with = and !=: * stays inside one
folder, ? is one character, and a ** segment crosses folders (e.g.
path=docs/product/*, path=docs/**, id=**/index); quote the value to match a
literal *. Edge traversal uses edge-type-> (outgoing) or edge-type<- (incoming) and
may chain multi-hop. The one term after the arrow (a predicate, NOT term,
or parenthesized group) constrains the linked node, e.g.
blocks-> (status=open OR status=wip). ->+ repeats the hop to any depth
and ->{2}, ->{1,3} or ->{2,} a number of times, stopping on cycles. An
edge type's inverse label walks it backwards (depended-on-by-> is
depends-on<-). Traversal shortcuts: tree=id, parent=id, root=id, each
optionally qualified by a hierarchy alias (e.g. tree:wbs=id) set via
hierarchy on an edge type in tusk.toml; parent-is-source = true there
means the parent names its children, and max-depth caps tree= and
root=. Recency
shortcut: modified-since: a duration or ISO date (e.g. modified-since:7d,
modified-since:2026-05-23). Combine with AND, OR, NOT, and parens. (Both
: and = bind property comparisons; pick whichever reads better.) Output
is a tab-aligned table of id, type, title, path.

Use --sort to order by one or more keys (prefix +/-), --take N to limit,
and --skip M to paginate. Use --include to expand each row with body, edges,
or properties (comma-separated). Use --fields to keep only the named fields
of each row in compact and JSON output (properties.<name> keeps one
property; an unknown name is an error, as on tusk query).
Use --format to pick compact or JSON output: the bare default is the
tab-aligned table above, and once --include/--fields is set it is compact
at a TTY and JSON when piped. --json (or --format json) forces JSON. For
structural-and-semantic ranking, use "tusk query" with --semantic.

```
tusk node list [filter] [flags]
```

### Examples

```
  # All open tickets, highest priority first
  tusk node list 'type=ticket AND status=open' --sort '-priority'

  # Expand rows with body and edges
  tusk node list type=ticket --include body,edges

  # Page 2 of 20 most-recently-modified notes
  tusk node list type=note --sort '-modified' --take 20 --skip 20

  # Notes touched in the last 48 hours
  tusk node list 'type=note AND modified-since:48h'

  # Pipe a single id into "node get"
  tusk node list 'type=ticket AND priority=1' --take 1 | awk 'NR==2 {print $1}' | xargs tusk node get
```

### Options

```
      --fields strings      keep only these fields of each row (comma-separated; properties.<name> for one property)
      --format string       output format: compact|json (default: tab-aligned table; with --include/--fields, compact for TTY and json when piped)
  -h, --help[=true|false]   help for list
      --include strings     expand rows: body|edges|properties|paths (comma-separated)
      --json[=true|false]   emit structured JSON (sugar for --format json)
      --skip int            skip the first M rows (requires --take)
      --sort string         sort spec, e.g., +priority,-due,+modified
      --take int            limit results to N rows
```

### Options inherited from parent commands

```
  -v, --verbose[=true|false]   emit debug-level logs to stderr
  -C, --workspace dir          run as if started in dir: find tusk.toml from there instead of the working directory (default $TUSK_WORKSPACE)
```

### SEE ALSO

* [tusk node](tusk_node.md)	 - Manage individual nodes (create, get, render, list, modify, move, delete)

