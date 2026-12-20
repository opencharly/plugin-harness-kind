package schema

// hook.cue — the `hook:` kind's authored body IS the contract's #Hook (DESIGN §15).
//
// The definition has one home (D-SCH-2, D-PAT-2): this package imports the `spec` module and
// restates nothing. The hook's script is the file at the node's `location`, emitted as it stands:
// the node never names the script's language, which is the file's own (DESIGN §15).

import "github.com/opencharly/spec/schema"

// #HookInput — the `hook:` node's body, under the contract's own definition.
#HookInput: schema.#Hook
