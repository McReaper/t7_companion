package gdt

// StopsPlayers tells whether a player bumps into a material, a clip for them or
// a solid surface. Water, a clip for missiles and the sky say nowhere that they
// aren't solid, and are not: in zm_giant.d3dbsp the brushes of the first two
// have neither the solid nor the player bit, and in game a player walks and
// falls through the sky. A material no GDT defines is taken
// for a wall, as the tools' own default is.
func (w *Workspace) StopsPlayers(material string) bool {
	fields, err := w.resolvedTyped(material, "material")
	if err != nil {
		return true
	}
	on := func(key string) bool { return field(fields, key) == "1" }
	soft := on("nonSolid") || on("nonColliding") || on("missileClip") || on("sky") || field(fields, "surfaceType") == "water"
	return on("playerClip") || !soft
}
