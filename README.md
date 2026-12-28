# plugin-harness-kind

The kind `marketplace`: the skills and hooks that a repository publishes for the harnesses.

## What it provides

- `kind:marketplace` — who publishes the marketplace, in which repository, and its families. A harness, the
  program an agent runs in, installs each family as its own bundle. A skill names its family itself, in
  its own entry.

`charly box validate` refuses two families that name the same bundle, and the error names the families that share it.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly:

```yaml
my-marketplace:
  marketplace:
    description: The skills of my organisation.
    caption: My skills            # the words a harness shows
    imprint: my-skills            # the name a harness knows the marketplace by
    keeper: My organisation      # who answers for it
    codebase: my-org/marketplace  # the repository it is published in
    license: MIT
    family:
      core: {bundle: my-core}     # the skills with `family: core`, installed as my-core
```

Run `charly box validate` in the repository's root to check the entry.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-harness-kind/plugin-harness-kind/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
