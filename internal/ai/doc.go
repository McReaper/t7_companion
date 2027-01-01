// Package ai reads the files an AI runs on as one: its behavior tree (.ai_bt,
// JSON) names the substates of its anim state machine (.ai_asm, JSON), whose
// selectors are tables of its anim selector table (.ai_ast, CSV blocks), whose
// aliases its anim mapping tables (.ai_am, CSV) turn into xanims. An aitype
// names one of each, and up to three mapping tables, an alias being in any of
// them. It backs ai_get (internal/cli/ai_get.go).
//
// It hands over what the files say, side by side, and judges nothing: a name one
// file gives and the next doesn't hold is there with nothing beside it, and what
// that is worth is the linker's to say, or the game's. Names are matched whatever
// their case, as the engine does.
//
// The functions a tree calls are registered by scripts, as "name", &function:
// each comes with the scripts that do, and with a map, whether the scripts it
// loads hold one, followed from #using to #using (scripts.go). The subtree a
// link_node names isn't read.
package ai
