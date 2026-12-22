// The kinds `skill`, `hook`, `marketplace` and `doc`: the body of each node (D-SCH-10). What another
// module uses too is spec's; the rest is defined here.
//
// params/cue_types_gen.go is generated from this package; schema_test.go holds the two together.

package schema

import "github.com/opencharly/spec/schema"

// #Skill — a skill or, with `agent:`, an agent definition. Its text is the file at `location` and never
// stands in the node, and its moniker is that file's frontmatter `name` (D-KIND-6).
#Skill: {schema.#SkillFields...}
