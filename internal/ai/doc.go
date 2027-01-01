// Package ai reads the files an AI runs on as one: its behavior tree (.ai_bt,
// JSON) names the substates of its anim state machine (.ai_asm, JSON), whose
// selectors are tables of its anim selector table (.ai_ast, CSV blocks), whose
// aliases its anim mapping tables (.ai_am, CSV) turn into xanims. An aitype
// names one of each, and up to three mapping tables: the first holds every
// alias, the others replace the xanims of some. A vehicle has no tree. It backs
// ai_get and ai_check (internal/cli/ai_get.go, ai_check.go).
//
// Read hands over what the files say, side by side, and judges nothing: a name
// one file gives and the next doesn't hold is there with nothing beside it.
// Names and keys are matched whatever their case, as the linker does.
//
// Check says what of it the linker refuses (check.go; check_tree.go and
// check_machine.go for the two JSON files). A rule is an Error only when a real
// link, of a stock AI with that one thing broken, failed on it, and it finds
// nothing on a stock AI that links. What links without a word is a Note.
//
// The functions a tree calls are registered by scripts, as "name", &function:
// each comes with the scripts that do, and with a map, whether the scripts it
// loads hold one, followed from #using to #using (scripts.go). The tree a
// link_node names is read as part of the one that names it.
package ai
