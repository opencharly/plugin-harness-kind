package schema

// skill.cue — the `skill:` kind's authored body IS the contract's #Skill (DESIGN §15).
//
// The definition has one home (D-SCH-2, D-PAT-2): this package imports the `spec` module and
// restates nothing, so a field the contract adds, renames or retires reaches this gate the
// moment the plugin's module pin moves — there is no copy to keep in step.

import "github.com/opencharly/spec/schema"

// #SkillInput — the `skill:` node's body, under the contract's own definition.
#SkillInput: schema.#Skill
