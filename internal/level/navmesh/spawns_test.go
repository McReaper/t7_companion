package navmesh

import (
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

// entities are written as `key=value,…`, one a line.
func entities(t *testing.T, lines string) []*mapfile.Entity {
	t.Helper()
	var b strings.Builder
	for l := range strings.Lines(strings.TrimSpace(lines)) {
		b.WriteString("{\n")
		for kv := range strings.SplitSeq(strings.TrimSpace(l), ",") {
			k, v, _ := strings.Cut(kv, "=")
			b.WriteString(`"` + k + `" "` + v + "\"\n")
		}
		b.WriteString("}\n")
	}
	m, err := mapfile.Parse([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return m.Entities
}

func TestSpawns(t *testing.T) {
	got := Spawns(entities(t, `
classname=worldspawn,origin=9 9 9
classname=info_player_start,origin=1 0 0,guid=DF099812
classname=info_player_start_coop
classname=actor_spawner_zm_dog,origin=2 0 0,targetname=pen
classname=mp_dm_spawn,origin=3 0 0
classname=info_volume,targetname=start_zone,target=start_spots,script_noteworthy=player_volume
classname=info_volume,targetname=sound,target=room_tone
classname=trigger_use,target=chest,script_noteworthy=player_volume
classname=script_struct,targetname=start_spots,script_noteworthy=riser_location dog_location,origin=4 0 0
classname=script_struct,targetname=start_spots,origin=5 0 0
classname=script_struct,targetname=room_tone,origin=6 0 0
classname=script_struct,targetname=chest,origin=6 0 0
classname=script_struct,script_noteworthy=riser_location,origin=6 0 0
classname=script_struct,targetname=player_respawn_point,target=back,origin=6 0 0
classname=script_struct,targetname=back,origin=7 0 0
classname=script_struct,targetname=initial_spawn_points,script_noteworthy=initial_spawn,origin=8 0 0
classname=script_struct,targetname=exterior_goal,target=back,origin=9 0 0
classname=script_model,targetname=start_spots,origin=6 0 0`))
	want := []Spawn{
		{"info_player_start", "", "df099812", vec{1, 0, 0}},
		{"info_player_start_coop", "", "", vec{}},
		{"actor_*", "actor_spawner_zm_dog", "", vec{2, 0, 0}},
		{"mp_dm_spawn", "", "", vec{3, 0, 0}},
		{"riser_location dog_location", "start_spots", "", vec{4, 0, 0}},
		{"no script_noteworthy", "start_spots", "", vec{5, 0, 0}},
		{"player_respawn_point", "back", "", vec{7, 0, 0}},
		{"initial_spawn_points", "initial_spawn_points", "", vec{8, 0, 0}},
		{"exterior_goal", "exterior_goal", "", vec{9, 0, 0}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

// The spawns with no face come first, then by kind and by piece, each group's
// farthest from its face first.
func TestLay(t *testing.T) {
	m := New(&hkt.Mesh{Faces: []hkt.Face{square(0, 0, 0, 1), square(100, 0, 0, 0), square(500, 0, 50)}})
	at := func(kind, name string, x, z float64) Spawn { return Spawn{Kind: kind, Name: name, At: vec{x, 50, z}} }
	got := m.Lay([]Spawn{at("riser", "island", 550, 50), at("riser", "on", 50, 0), at("riser", "over", 150, 20), at("riser", "beside", 230, 0),
		at("dog", "off", 50, 100.1), at("dog", "edge", 50, 100), at("riser", "gone", 5000, 0)}, 100)
	type line struct {
		kind  string
		piece int
		names string
	}
	var lines []line
	for _, g := range got {
		l := line{g.Kind, g.Piece, ""}
		for _, s := range g.Stands {
			l.names += s.Name + " "
		}
		lines = append(lines, l)
	}
	want := []line{{"dog", -1, "off "}, {"riser", -1, "gone "}, {"dog", 0, "edge "}, {"riser", 0, "beside over on "}, {"riser", 1, "island "}}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("\n got %v\nwant %v", lines, want)
	}
	if s := got[3].Stands; s[0].Off != 30 || s[0].Up != 0 || s[1].Off != 0 || s[1].Up != -20 {
		t.Errorf("how far their faces are: %+v", s)
	}
}
