package world

import (
	"testing"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

func TestFaceTurnsInPlace(t *testing.T) {
	m := testMap(t,
		".....",
		"..@..",
		".....",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	start := ana.Pos
	s := &steps{t0}
	for _, dir := range []string{protocol.Left, protocol.Up, protocol.Right, protocol.Down} {
		r := d.Face("ana", dir, s.next())
		if !r.OK || ana.Facing != dir || ana.Pos != start {
			t.Fatalf("face %s: ok=%v facing=%s pos=%v", dir, r.OK, ana.Facing, ana.Pos)
		}
	}
	// Facing the way one already looks changes nothing and says nothing.
	if r := d.Face("ana", protocol.Down, s.next()); !r.OK || len(r.Events) != 0 {
		t.Fatalf("same facing: %+v", r)
	}
	if r := d.Face("ana", "nowhere", s.next()); r.OK {
		t.Fatal("a bad direction should be refused")
	}
}

func TestFaceIsFreeAuPas(t *testing.T) {
	m := testMap(t,
		".......",
		".@.....",
		".......",
	)
	d := joined(t, m, "ana")
	c, _ := d.spawn("rongeur-racine", Point{4, 1}, false)
	still(c)
	spot(d, c, "ana")
	ana := d.Player("ana")
	if !d.engaged(ana) {
		t.Fatal("ana should be au pas")
	}
	s := &steps{t0}
	before := d.ct
	if r := d.Face("ana", protocol.Up, s.next()); !r.OK {
		t.Fatalf("face au pas: %+v", r)
	}
	if d.ct != before || ana.turnAt > d.ct {
		t.Fatalf("turning should cost no tick: ct %d→%d, turnAt %d", before, d.ct, ana.turnAt)
	}
	// And the next real action is still ana's to take.
	if r := d.Move("ana", protocol.Up, s.next()); !r.OK {
		t.Fatalf("move after turning: %+v", r)
	}
}

func TestFaceGetsOutOfBed(t *testing.T) {
	m := testMap(t,
		"...",
		".@.",
		"...",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	ana.Sleeping = true
	if r := d.Face("ana", protocol.Left, t0); !r.OK || ana.Sleeping || ana.Facing != protocol.Left {
		t.Fatalf("turning in bed: ok=%v sleeping=%v", r.OK, ana.Sleeping)
	}
}
