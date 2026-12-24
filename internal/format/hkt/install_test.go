package hkt

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Every navmesh compiled on this install reads whole: the face beside one has it
// beside too, and the pieces they make are those of the graph Havok drew over
// the same faces, which the traversals aren't in.
func TestCompiledMeshesReadWhole(t *testing.T) {
	root := os.Getenv("TA_TOOLS_PATH")
	if root == "" {
		t.Skip("set TA_TOOLS_PATH to read the install's compiled navmeshes")
	}
	files, _ := filepath.Glob(filepath.Join(root, "share", "raw", "maps", "*", "*_navmesh.hkt"))
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		m, err := Read(b)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(p), err)
			continue
		}
		beside := make([][]int, len(m.Faces))
		for i, f := range m.Faces {
			beside[i] = f.Beside
			for _, o := range f.Beside {
				if !slices.Contains(m.Faces[o].Beside, i) {
					t.Errorf("%s: face %d is beside %d, not the other way round", filepath.Base(p), i, o)
				}
			}
		}
		ours, theirs := pieces(beside), havoks(b)
		same := map[[2]int]bool{}
		for i := range ours {
			same[[2]int{ours[i], theirs[i]}] = true
		}
		if n, h := count(ours), count(theirs); n != h || n != len(same) {
			t.Errorf("%s: %d pieces, Havok's graph has %d, %d pairs of them", filepath.Base(p), n, h, len(same))
		}
		t.Logf("%s: %d faces in %d pieces, %d traversals, %d seeds", filepath.Base(p), len(m.Faces), count(ours), len(m.Links), len(m.Seeds))
	}
}

// havoks is the piece of Havok's own graph each face is in: a node of it is a
// cluster of faces.
func havoks(b []byte) []int {
	all, _ := readAll(b)
	graph := all["hkaiDirectedGraphExplicitCost"]
	edges := graph.structs("edges")
	var next [][]int
	for _, n := range graph.structs("nodes") {
		var to []int
		for _, e := range edges[n.int("startEdgeIndex"):][:n.int("numEdges")] {
			to = append(to, e.int("target"))
		}
		next = append(next, to)
	}
	part := pieces(next)
	var out []int
	for _, f := range all["hkaiNavMesh"].structs("faces") {
		out = append(out, part[f.int("clusterIndex")])
	}
	return out
}

// pieces numbers what is joined, from what is next to each.
func pieces(next [][]int) []int {
	part := slices.Repeat([]int{-1}, len(next))
	for i := range next {
		if part[i] >= 0 {
			continue
		}
		part[i] = i
		for group := []int{i}; len(group) > 0; group = group[1:] {
			for _, o := range next[group[0]] {
				if part[o] < 0 {
					part[o] = i
					group = append(group, o)
				}
			}
		}
	}
	return part
}

func count(part []int) int {
	seen := map[int]bool{}
	for _, p := range part {
		seen[p] = true
	}
	return len(seen)
}
