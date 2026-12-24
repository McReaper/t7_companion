package gdt

// StopsPlayers tells whether a player bumps into a material, a clip for them or
// a solid surface, and whether it is a sky. Water and a clip for missiles say
// nowhere that they aren't solid, and are not: in zm_giant.d3dbsp their brushes
// have neither the solid nor the player bit. A material no GDT defines is taken
// for a wall, as the tools' own default is.
func (w *Workspace) StopsPlayers(material string) (stops, sky bool) {
	fields, err := w.resolvedTyped(material, "material")
	if err != nil {
		return true, false
	}
	on := func(key string) bool { return field(fields, key) == "1" }
	soft := on("nonSolid") || on("nonColliding") || on("missileClip") || field(fields, "surfaceType") == "water"
	return on("playerClip") || !soft, on("sky")
}
