# plugin-harness-kind

The `skill` / `hook` / `marketplace` / `doc` **harness-surface kinds** — the
plugin KIND serving the four first-party harness and documentation kind words
over the method table (DESIGN §15).

A `skill:` node carries the skill's `description`, `family`, `category`,
`trigger`, `agent` and `owner`, and the `location` of the file its repo owns: a
`SKILL.md` with its `references/<stem>.md` beside it, or an agent definition's
file. The file's frontmatter `name` is the skill's moniker, the name a harness
knows it by. A `hook:` node carries the event, matcher and mode of the script at
its `location`; the node never names the script's language, which is the
script's own. A `marketplace:` node carries the corpus's caption, imprint,
keeper, codebase, homepage and license, the family map with each family's
`bundle`, and the settings. A `doc:` node carries a repository's
documentation-site node.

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
`hook` bodies feed the hook emission and settings wiring; the
`marketplace` body feeds the plugin.json / marketplace.json / profiles.json /
settings.json generated surface.

## How to use it

Author the kind in a candy's `charly.yml`:

```yaml
my-skill:
  skill:
    description: What the skill covers and when to load it.
    location: .agents/skills/my-skill/SKILL.md
    family: myfamily
    owner: my-plugin

guard-push:
  hook:
    description: Refuses a force-push before it reaches the remote.
    location: .agents/hooks/guard-push.sh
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
