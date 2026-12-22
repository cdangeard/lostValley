package world

import (
	"strings"
	"testing"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// The real valley, and a save from the 96 × 104 one before it.
func TestAnOldSaveKeepsItsFarmOnTheRedrawnValley(t *testing.T) {
	m, err := LoadMap("../../../assets/maps/valley.json")
	if err != nil {
		t.Fatal(err)
	}
	c := testContent(t)
	d := NewDomain(m, c, 1)
	d.Join("ana", "ana", t0)
	snap, _ := d.Snapshot(t0)

	claim := []byte(strings.Repeat("0", 96*104))
	for y := 8; y < 20; y++ {
		for x := 2; x < 25; x++ {
			claim[y*96+x] = '1'
		}
	}
	// A plot and a fence where the map now has trees, a well where the river
	// now runs.
	var trees []Point
	for _, r := range d.resources {
		if r.Kind == "arbre" && r.At.Y > 34 && m.Cultivable(r.At) && len(trees) < 2 {
			trees = append(trees, r.At)
		}
	}
	var water Point
	for x := 0; x < m.Width; x++ {
		if m.Water(Point{x, 24}) {
			water = Point{x, 24}
			break
		}
	}
	if len(trees) < 2 || water == (Point{}) {
		t.Fatal("no trees or water to test with")
	}
	snap.Domain.Claim = string(claim)
	snap.Domain.Plots = []PlotState{
		{X: 4, Y: 18, State: protocol.PlotCrop, Crop: "navet"},
		{X: trees[0].X, Y: trees[0].Y, State: protocol.PlotTilled},
	}
	snap.Domain.Buildings = []BuildingState{
		{ID: 1, Kind: BuildingFence, X: trees[1].X, Y: trees[1].Y},
		{ID: 2, Kind: "puits", X: water.X, Y: water.Y},
	}
	// Grown by itself on what is now a road, and in what is still a meadow.
	road, meadow := Point{}, Point{}
	for y := 24; y < 34; y++ {
		for x := 40; x < 70; x++ {
			p := Point{x, y}
			if d.resAt[p] != nil {
				continue
			}
			switch m.Biome(p) {
			case "chemin":
				road = p
			case "prairie":
				meadow = p
			}
		}
	}
	snap.Domain.Resources = []ResourceState{
		{ID: FirstWildID, Kind: "arbre", X: road.X, Y: road.Y, Hits: 3},
		{ID: FirstWildID + 1, Kind: "arbre", X: meadow.X, Y: meadow.Y, Hits: 3},
	}

	d2 := NewDomain(m, c, 1)
	d2.Restore(snap)
	if !d2.Claimed(Point{24, 19}) {
		t.Error("the claimed land was lost")
	}
	if d2.plots[Point{4, 18}] == nil || d2.plots[trees[0]] == nil {
		t.Error("a plot was lost")
	}
	if d2.bAt[trees[1]] == nil {
		t.Error("the fence was lost to a tree")
	}
	if d2.bAt[water] != nil {
		t.Error("a well stands in the river")
	}
	for item, n := range c.Buildings["puits"].Cost {
		if d2.chest[item] < n {
			t.Errorf("the lost well should give back %d %s, chest has %d", n, item, d2.chest[item])
		}
	}
	if d2.resAt[road] != nil || d2.resAt[meadow] == nil {
		t.Error("wild trees should stay on meadows and leave the new roads")
	}
}

// Every landmark can be walked to, and no road is cut off.
func TestLandmarksCanBeReached(t *testing.T) {
	m, err := LoadMap("../../../assets/maps/valley.json")
	if err != nil {
		t.Fatal(err)
	}
	d := NewDomain(m, testContent(t), 1)
	reach := d.reachable(m.WakeSpot())
	for at, text := range m.Steles {
		ok := false
		for _, dir := range []string{protocol.Up, protocol.Down, protocol.Left, protocol.Right} {
			ok = ok || reach[at.Step(dir)]
		}
		if !ok {
			t.Errorf("cannot walk to %v: %s", at, text)
		}
	}
	// Roads and bridges are never cut off by what the map grows.
	for _, p := range m.BiomeTiles("chemin") {
		if !reach[p] {
			t.Errorf("the road at %v is cut off", p)
		}
	}
}
