# plugin-harness-kind

The `skill` / `hook` / `marketplace` / `doc` **harness-surface kinds** — the
entities that carry a candy's harness and documentation inputs.

A `skill:` node is a sibling top-level entity in a candy's `charly.yml` carrying
the skill's ROUTING metadata (`family`/`owner`/`triggers`) while its prose is
authored in the file the repo owns — `.agents/skills/<name>/SKILL.md` (plus
`references/<stem>.md`) — the in-line `content:`/`description:` form staying
accepted until the relocation's final leg; a `hook:` node
carries a `.claude/hooks/*` gate script; a `marketplace:` node carries the single
harness/marketplace config (families + settings); a `doc:` node carries a
repository's documentation-site node (DESIGN's `#Doc`).

## What it provides

| Capability | Surface |
|---|---|
| `kind:skill` | the `skill:` entity — routing metadata plus the prose file its repo owns |
| `kind:hook` | the `hook:` entity — a `.claude/hooks/*` gate script |
| `kind:marketplace` | the `marketplace:` entity — the harness/marketplace config |
| `kind:doc` | the `doc:` entity — the documentation site's node |

All four are **flat kinds** (`Structural:false` — no deploy members): their
self-contained values ride `op.Params`, are validated at load against this
plugin's served `#SkillInput` / `#HookInput` / `#MarketplaceInput` / `#DocInput`
schemas, and fold into `uf.PluginKinds["skill"|"hook"|"marketplace"|"doc"][name]`
as opaque JSON.

The plugin is **compiled-in** — the words must be recognized on every parse
(validate/build/deploy) without an out-of-process build. The `skill` bodies feed
both the `ai.opencharly.skill` OCI label and the regenerated marketplace corpus;
`hook` bodies feed the `.claude/hooks/*` emission; the `marketplace` body feeds
the plugin.json / marketplace.json / profiles.json / settings.json surface.

## How to use it

Author the kind in a candy's `charly.yml`:

```yaml
my-skill:
  skill:
    name: my-skill
    family: myfamily
    owner: my-plugin
    description: |-
      What the skill covers and when to load it.
    content: |
      # my-skill
      ...
```

## Layout

- `candy/plugin-harness-kind/` — the plugin module: `plugin.go` (the provider +
  `NewProvider()`/`NewMeta()` + the `OpLoad` decode), `schema/skill.cue`,
  `schema/hook.cue`, `schema/marketplace.cue`, `schema/doc.cue`,
  `cmd/serve/main.go`.
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-internals:plugin` — the plugin/provider model, including
  the flat `kind` class. This candy carries no `skill:` entity of its own.
- `/charly-internals:guidance` — how a skill is written; `/charly-internals:marketplace`
  — the corpus.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
