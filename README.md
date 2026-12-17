# plugin-harness-kind

The `skill` / `hook` / `marketplace` / `doc` **harness-surface kinds** — the
plugin KIND serving the four first-party harness and documentation kind words
over the method table (DESIGN §15).

A `skill:` node carries the skill's routing metadata (`description`, `family`,
`category`, `trigger`, `agent`, `owner`) while its prose is authored in the file
the repo owns — `.agents/skills/<name>/SKILL.md` (plus `references/<stem>.md`); a
`hook:` node carries the event, matcher, mode and language of a
`.agents/hooks/<name>.<language>` script; a `marketplace:` node carries the
family map and settings; a `doc:` node carries a repository's documentation-site
node.

## What it provides

| Capability | Surface |
|---|---|
| `kind:skill` | the `skill:` entity (DESIGN's `#Skill`) |
| `kind:hook` | the `hook:` entity (DESIGN's `#Hook`) |
| `kind:marketplace` | the `marketplace:` entity (DESIGN's `#Marketplace`) |
| `kind:doc` | the `doc:` entity (DESIGN's `#Doc`) |

Each word's `resolve` row returns the node's resolved value — its canonical
schema document, decoded through the contract's own Go type — and its digest;
each word's `validate` row answers `#ValidateOutput` diagnostics. The served
schema imports `github.com/opencharly/spec/schema` and restates nothing: the
`#SkillInput` / `#HookInput` / `#MarketplaceInput` / `#DocInput` definitions
are the contract's `#Skill` / `#Hook` / `#Marketplace` / `#Doc`.

The plugin is **compiled-in** — the words must be recognized on every parse
(validate/build/deploy) without an out-of-process build — or **fetched** and
served out-of-process by `cmd/serve` through `transport.Main`, the same server
in both placements. The `skill` bodies feed the regenerated marketplace corpus;
`hook` bodies feed the `.agents/hooks/*` emission and settings wiring; the
`marketplace` body feeds the plugin.json / marketplace.json / profiles.json /
settings.json generated surface.

## How to use it

Author the kind in a candy's `charly.yml`:

```yaml
my-skill:
  skill:
    description: What the skill covers and when to load it.
    family: myfamily
    owner: my-plugin

guard-push:
  hook:
    description: Refuses a force-push before it reaches the remote.
    event: pre_tool_use
    matcher: Bash
    when: {contains: "git push"}
    mode: "0755"
```

## Layout

- `candy/plugin-harness-kind/` — the plugin module: `plugin.go` (`NewServer()`,
  `NewMeta()`, the typed `resolve` and `validate` rows), `schema/skill.cue`,
  `schema/hook.cue`, `schema/marketplace.cue`, `schema/doc.cue` (the contract
  imports), `cmd/serve/main.go` (the out-of-process shim).
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-internals:plugin` — the plugin/provider model, including
  the flat `kind` class. This candy carries no `skill:` entity of its own.
- `/charly-internals:guidance` — how a skill is written; `/charly-internals:marketplace`
  — the corpus.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
