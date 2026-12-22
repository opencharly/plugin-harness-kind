# plugin-harness-kind

The kinds `skill`, `hook`, `marketplace` and `doc`: the skills and hooks a repository gives the
harnesses, the marketplace that publishes them, and a repository's part of the documentation site.

## What it provides

- `kind:skill` — a skill, or an agent definition: the file it stands in, its family, its triggers and
  the candy it belongs to.
- `kind:hook` — a script a harness runs on an event.
- `kind:marketplace` — a corpus of skills and hooks: who publishes it, and its families, each
  installed as its own bundle.
- `kind:doc` — what the documentation site takes from a repository.

Validation also finds what the fields alone cannot show, and each of these is an error:

- a skill whose location does not end in its name: `<name>/SKILL.md`, or `<name>.md` for an agent
  definition. The name is `name` in the frontmatter of the file;
- a skill of a candy that a stack composes, when the skill's file is missing, or when the `references/`
  directory beside that file holds anything but `.md` files;
- two skills with one name, when a stack composes the candies of both or when both are in one `family`;
- two families of a marketplace with one bundle.

## Use it

The kinds are built into charly, so a repository's `charly.yml` names them directly:

```yaml
my-skill:
  skill:
    description: What the skill covers and when to load it.
    location: .agents/skills/my-skill/SKILL.md
    family: core
    owner: my-candy     # the candy the skill belongs to

my-reviewer:            # with `agent:`, an agent definition
  skill:
    description: What the agent does and when to start it.
    location: .agents/agents/my-reviewer.md
    family: core
    agent: {}

guard-push:
  hook:
    description: Refuses a force-push before it reaches the remote.
    location: .agents/hooks/guard-push.sh
    event: pre_tool_use
    matcher: Bash
    when: {contains: git push}
```

`charly box validate`, run in the repository's root, checks them.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-harness-kind/plugin-harness-kind/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
