// Package ai checks the files an AI runs on against one another: its behavior
// tree (.ai_bt, JSON) names the substates of its anim state machine (.ai_asm,
// JSON), whose selectors are tables of its anim selector table (.ai_ast, CSV
// blocks), whose aliases its anim mapping tables (.ai_am, CSV) turn into
// xanims. An aitype names one of each, and up to three mapping tables, an alias
// being in any of them. It backs ai_check (internal/cli/ai_check.go).
//
// An error is what the linker stops on, a warning what fails without a word in
// game. Names are compared whatever their case, as the engine does.
//
// A rule is only here if Treyarch's own files keep it (TestStockAIsAreClean,
// run where the mod tools are). Hence what isn't: a looping anim in a substate
// that isn't loopsync, a value of _animation_mocomp that ast_definitions.json
// doesn't list (scripts register theirs), a column it doesn't define.
//
// The functions a tree calls are registered by scripts, as "name", &function.
// One that no loaded script registers leaves the AI standing still, so with a
// map the scripts it loads are followed from #using to #using (scripts.go). The
// subtree a link_node names isn't read.
package ai
