# plugin-harness-kind — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the kind or the manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/*.cue`.
- `/charly-internals:marketplace` — before a change to what a marketplace says: the corpus is
  generated from it.

## The schema is the one source of a body

*Enforces: C4 (D-SCH-3, D-SCH-11).* **When:** you add, change or remove a field of the kind. **Do:** edit
`schema/marketplace.cue`, cite `schema.#Name` for a shape that `spec` defines, and run
`go test ./params -update`, which writes `params/cue_types_gen.go`. **Done
when:** `TestTheSchemaTakesAMarketplaceAndNothingElse` has a case for the change, and `go test ./...` passes
without `-update`. *Detail:* `/charly-internals:go`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the kind is and how a repository uses it.
- `schema/` — the body of the kind.
