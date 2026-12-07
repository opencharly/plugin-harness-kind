// schema/doc.cue — the self-contained CUE schema validating the `doc` kind's authored value:
// a repository's one documentation-site node. It carries the same authored keys as the core
// #Doc (spec's schema/doc.cue, which generates spec.Doc); the host validates against #DocInput
// at load and this plugin's Invoke canonicalises the body through spec.Doc. It is
// self-contained because a plugin schema cannot cite the spec contract yet (opencharly/sdk#490).
#DocInput: close({
	description!:   string & !=""
	// release_repo / extra_repo — owner/name (GitHub) or host/owner/name repositories
	// documented beside the project's own closure, each at its newest release.
	release_repo?:  [...#DocRepoInput]
	extra_repo?:    [...#DocRepoInput]
	// projection — the reference page sets the site emits; all seven by default.
	projection?:    [...("recipe" | "cli" | "registry" | "candy" | "box" | "plugin" | "landing")]
	// hand_authored — the hand-written trees of the site, which the generator never writes.
	hand_authored?: [...(string & !="")]
	// landing — the document the landing page is projected from; README.md unless authored.
	landing?:       *"README.md" | (string & !="")
})

#DocRepoInput: =~"^([a-z0-9-]+\\.[a-z0-9.-]+/)?[A-Za-z0-9-]+/[A-Za-z0-9_.-]+$" & !~"^github\\.com/"
