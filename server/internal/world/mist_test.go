package world

import (
	"strings"
	"testing"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

func TestMistIsExploredAroundThePlayer(t *testing.T) {
	m := testMap(t,
		"@.%%%%%%%%%%%%",
		"..%%%%%%%%%%%%",
		"..%%%%%%%%%%%%",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	sight := d.content.Mist.Sight
	if !ana.Explored(m, Point{sight, 0}) || ana.Explored(m, Point{sight + 1, 0}) {
		t.Fatalf("from the spawn ana sees %d tiles into the mist", sight)
	}
	if ana.Explored(m, Point{1, 0}) {
		t.Fatal("only mist tiles are explored")
	}
	// Walking in lifts the mist farther, for good.
	d.Move("ana", protocol.Right, t0)
	if !ana.Explored(m, Point{sight + 1, 0}) {
		t.Fatal("a step into the mist shows one tile more")
	}

	// It is saved, and comes back with the player.
	snap, _ := d.Snapshot(t0)
	w := d.Welcome("ana", "valley")
	if w.Explored == "" || snap.Players[0].Explored != w.Explored {
		t.Fatalf("explored not sent or not saved: %q / %q", w.Explored, snap.Players[0].Explored)
	}
	d2 := NewDomain(m, testContent(t), 1)
	d2.Restore(snap)
	if !d2.Player("ana").Explored(m, Point{sight + 1, 0}) {
		t.Fatal("explored tiles were not restored")
	}
}

func TestMistInfusionSeesFarther(t *testing.T) {
	m := testMap(t, "@.%%%%%%%%%%%%")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	far := Point{d.content.Mist.Sight + 2, 0}
	if ana.Explored(m, far) {
		t.Fatal("too far without the infusion")
	}
	d.setMeal(ana, "infusion-des-brumes")
	d.explore(ana)
	if !ana.Explored(m, far) {
		t.Fatal("the infusion of the mists shows 2 tiles more")
	}
}

func TestMistHidesThePlayerFromCreatures(t *testing.T) {
	m := testMap(t, "@%%%%%%%%%%%")
	d := joined(t, m, "ana")
	c, _ := d.spawn("loup-ronce", Point{5, 0}, false)
	turn(d, c)
	if c.Prey != "" {
		t.Fatalf("in the mist a wolf sees %d tiles, not 5", d.content.Mist.CreatureSight)
	}
	c.Pos = Point{3, 0}
	turn(d, c)
	if c.Prey != "ana" {
		t.Fatal("3 tiles away, the wolf should spot ana even in the mist")
	}
}

func TestClaimFromTheWiderValleyKeepsItsPlace(t *testing.T) {
	rows := make([]string, 64+4)
	for y := range rows {
		rows[y] = strings.Repeat(".", 96)
	}
	rows[0] = "@" + rows[0][1:]
	m := testMap(t, rows...)
	d := NewDomain(m, testContent(t), 1)
	old := []byte(strings.Repeat("0", 96*64))
	old[60*96+40] = '1'
	d.restoreClaim(string(old))
	if !d.Claimed(Point{40, 60}) {
		t.Fatal("a claim saved on the 96 × 64 valley should stay on the same tiles")
	}
}
