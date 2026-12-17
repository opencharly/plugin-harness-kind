package schema

// doc.cue — the `doc:` kind's authored body IS the contract's #Doc (DESIGN §15).
//
// The definition has one home (D-SCH-2, D-PAT-2): this package imports the `spec` module and
// restates nothing, so a field the contract adds, renames or retires reaches this gate the
// moment the plugin's module pin moves.

import "github.com/opencharly/spec/schema"

// #DocInput — the `doc:` node's body, under the contract's own definition.
#DocInput: schema.#Doc
