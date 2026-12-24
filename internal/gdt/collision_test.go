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
	for name, want := range map[string]bool{
		"s_wall": true, "s_clip": true, "s_water": false, "s_volume": false,
		"s_missile": false, "s_full": true, "s_pool": false, "s_pool_clip": true,
		"s_sky": false, "s_child": false, "s_nobody_defines": true,
	} {
		if got := w.StopsPlayers(name); got != want {
			t.Errorf("%s: stops %v, want %v", name, got, want)
		}
	}
}
