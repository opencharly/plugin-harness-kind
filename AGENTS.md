# plugin-harness-kind — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to a kind or the manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/*.cue`.
- `/charly-internals:marketplace` — before a change to what a skill, a hook or a marketplace says: the
  corpus is generated from them.

## The schema is the one source of a body

*Enforces: C4 (D-SCH-3, D-SCH-11).* **When:** you add, change or remove a field of a kind. **Do:** in
`candy/plugin-harness-kind/`, edit the kind's file in `schema/`, take a shape another module uses too
from `spec`, and run `go test ./params -update`, which writes `params/cue_types_gen.go`. **Done
when:** the same test passes without `-update`. *Detail:* `/charly-internals:go`.

## A rule over several nodes reads what core gives

*Enforces: C3 (D-ROLE-8).* **When:** you add or change a rule that needs more than the node's own body.
**Do:** take the other nodes, the stacks and the repository roots from the input of `validate`, and
read only files below those roots: core has already read the project, and the plugin may be a process
with an empty environment. **Done when:** a test asks a plugin process started with `plugintest`, once
with the rule kept and once with it broken. *Detail:* `/charly-internals:plugin`.

## The gate

Before a push, run the commands of every class the change has. The Go commands run in
`candy/plugin-harness-kind/`, and `charly box validate` runs in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml`, the plugin's manifest among them | `charly box validate` |

## Where things are documented

- `README.md` — what the four kinds are and how a repository uses them.
- `candy/plugin-harness-kind/schema/` — the body of each kind.
