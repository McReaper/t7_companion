package gdt

import "testing"

func TestStopsPlayersReadsTheMaterialsCollision(t *testing.T) {
	w := fixture(t)
	mat := func(name, fields string) string {
		return "\t\"" + name + "\" ( \"material.gdf\" )\r\n\t{\r\n" + fields + "\t}\r\n"
	}
	put(t, w, "source_data/solid.gdt", []byte("{\r\n"+
		mat("s_wall", "")+
		mat("s_clip", "\t\t\"nonSolid\" \"1\"\r\n\t\t\"playerClip\" \"1\"\r\n")+
		mat("s_water", "\t\t\"nonSolid\" \"1\"\r\n\t\t\"playerClip\" \"0\"\r\n")+
		mat("s_volume", "\t\t\"nonColliding\" \"1\"\r\n")+
		mat("s_missile", "\t\t\"missileClip\" \"1\"\r\n")+
		mat("s_full", "\t\t\"missileClip\" \"1\"\r\n\t\t\"playerClip\" \"1\"\r\n")+
		mat("s_pool", "\t\t\"surfaceType\" \"water\"\r\n")+
		mat("s_pool_clip", "\t\t\"surfaceType\" \"water\"\r\n\t\t\"playerClip\" \"1\"\r\n")+
		mat("s_sky", "\t\t\"sky\" \"1\"\r\n")+
		"\t\"s_child\" [ \"s_water\" ]\r\n\t{\r\n\t}\r\n}\r\n"))
	for name, want := range map[string][2]bool{
		"s_wall": {true, false}, "s_clip": {true, false}, "s_water": {false, false}, "s_volume": {false, false},
		"s_missile": {false, false}, "s_full": {true, false}, "s_pool": {false, false}, "s_pool_clip": {true, false},
		"s_sky": {true, true}, "s_child": {false, false}, "s_nobody_defines": {true, false},
	} {
		if stops, sky := w.StopsPlayers(name); stops != want[0] || sky != want[1] {
			t.Errorf("%s: stops %v, sky %v, want %v", name, stops, sky, want)
		}
	}
}
