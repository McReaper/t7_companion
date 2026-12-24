// Package bounds finds where a player leaves a map, from its .map file and the
// prefabs it places: a gap in the clip nobody walked to yet, over a fall for
// ever or a floor no zone holds. cod2map's leak check sees neither, the sky box
// around the map being whole.
//
// It walks a player's body through the map, a column at a time (grid): the
// scene is cut in columns 2 units a side, each with the stretches of its height
// where something stops a player, and the body, 30 wide, stands on the highest
// of those under it that it can climb to (flood.to). It walks everywhere first
// (18 up), then jumps from everywhere it walked: 50 up, or over an edge along an
// arc 220 long (jump), the sprinting jump of Treyarch's Scale_Standards.pdf.
// A player rises before they move, so a ceiling stops them (flood.move).
//
// What stops a player is what the engine says (scene): the world's brushes and
// patches with a solid or playerClip material, but not those flagged
// nonColliding or weaponClip, and not the sky, which a player walks and falls
// through; and brush models, but not the doors players buy.
// A trigger_hurt of 20 or more, a kill_brush or a trigger_out_of_bounds takes care of whoever
// gets there: past one is no opening. In a map with zones, a floor none of them
// holds is one, _zm.gsc killing the player there.
//
// The rules are held to Treyarch's own maps, which have no opening
// (TestStockMapsAreClosed): a new rule that finds one there is wrong. A model
// that brings its own collision (use_collmap) isn't read, only counted, and
// nobody mantles: they don't in zombies.
package bounds
