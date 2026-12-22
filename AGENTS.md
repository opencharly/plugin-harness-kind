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

*Enforces: C4 (D-SCH-3, D-SCH-11).* **When:** you add, change or remove a field of a kind. **Do:** edit
the kind's file in `schema/`, take a shape another module uses too from `spec`, and run
`go test ./params -update`, which writes `params/cue_types_gen.go`. **Done
when:** the same test passes without `-update`. *Detail:* `/charly-internals:go`.

## A rule over several nodes reads what core gives

*Enforces: C3 (D-ROLE-8, D-PROTO-13).* **When:** you add or change a rule that needs more than the node's
own body. **Do:** take the other nodes and the stacks from the input of `validate`, and open only files of
the node it validates, below its `repo_root`: core has already read the project, and no directory of
another node is given. Of another node's body, read only the fields the rule needs and hold each value
to its own definition in `spec` (`#Name` for a family): that node may come from another release of this
plugin. **Done when:** a test calls `validate` on a plugin process started with `plugintest`, once with
input that keeps the rule and once with input that breaks it. *Detail:* `/charly-internals:plugin`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the four kinds are and how a repository uses them.
- `schema/` — the body of each kind.
