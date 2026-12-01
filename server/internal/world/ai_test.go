package world

import (
	"testing"
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// turn lets c act once now.
func turn(d *Domain, c *Creature) []Event {
	c.readyAt = d.ct
	return d.act(c)
}

func TestTreesHideThePlayer(t *testing.T) {
	m := testMap(t,
		"........",
		".@..T...",
		"........",
		"........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	c, _ := d.spawn("loup-ronce", Point{6, 1}, false)
	turn(d, c)
	if c.Prey != "" || d.engaged(ana) {
		t.Fatalf("the tree hides ana: prey %q, engaged %v", c.Prey, d.engaged(ana))
	}
	// Out from behind the tree, in plain view.
	ana.Pos = Point{2, 3}
	at := c.Pos
	events := turn(d, c)
	if c.Prey != "ana" || c.Alert != protocol.AlertSpotted || count[protocol.Creature](events) == 0 {
		t.Fatalf("the wolf should spot ana: prey %q alert %q", c.Prey, c.Alert)
	}
	if !d.engaged(ana) {
		t.Fatal("a wolf on the hunt 5 tiles away puts ana au pas")
	}
	// It stopped a beat to show its "!": it has not moved.
	if c.Pos != at {
		t.Fatalf("the wolf moved on the turn it spotted ana: %v", c.Pos)
	}
}

func TestCreaturesTooFarDoNotNotice(t *testing.T) {
	m := testMap(t, ".@.........")
	d := joined(t, m, "ana")
	c, _ := d.spawn("rongeur-racine", Point{6, 0}, false) // sight 3, 5 tiles away
	for i := 0; i < 5; i++ {
		turn(d, c)
		c.Pos = Point{6, 0}
	}
	if c.Prey != "" {
		t.Fatal("a rodent sees 3 tiles, not 5")
	}
	// Right next to it, nobody goes unnoticed, even au pas.
	c.Pos = Point{2, 0}
	if !d.engaged(d.Player("ana")) {
		t.Fatal("a hostile creature right next to ana puts her au pas")
	}
}

func TestLostPreyIsSearchedThenForgotten(t *testing.T) {
	m := testMap(t,
		"..........",
		".@.....#..",
		".......#..",
		"..........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	c, _ := d.spawn("scarabee-galet", Point{4, 1}, false)
	turn(d, c)
	if c.Prey != "ana" {
		t.Fatal("the beetle should spot ana")
	}
	seen := c.lastSeen
	// Ana slips behind the rocks, out of sight.
	ana.Pos = Point{9, 1}
	c.Pos = Point{3, 1}
	turn(d, c)
	if c.Alert != protocol.AlertSearching {
		t.Fatalf("out of sight, the beetle looks for her: alert %q", c.Alert)
	}
	for i := 0; i < 20 && c.Prey != ""; i++ {
		turn(d, c)
	}
	if c.Prey != "" || c.Alert != "" {
		t.Fatalf("the beetle should give up: prey %q alert %q", c.Prey, c.Alert)
	}
	if cheb(c.Pos, seen) > 1 {
		t.Fatalf("it should have looked where it saw her last (%v), it is at %v", seen, c.Pos)
	}
	if d.engaged(ana) {
		t.Fatal("ana is no longer au pas once it gave up")
	}
	// Having given up, it does not come right back at her.
	ana.Pos = Point{c.Pos.X - 3, c.Pos.Y}
	if d.Walkable(ana.Pos) {
		turn(d, c)
		if c.Prey != "" {
			t.Fatal("it just gave up: it leaves her be for a few ticks")
		}
	}
}

func TestLeashBringsItHome(t *testing.T) {
	m := testMap(t, "@..................................")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	c, _ := d.spawn("ronceau", Point{30, 0}, false) // laisse 8
	spot(d, c, "ana")
	c.Pos = Point{21, 0} // far from its den now
	ana.Pos = Point{17, 0}
	turn(d, c)
	if c.Prey != "" || c.roamTo == nil || *c.roamTo != c.Den {
		t.Fatalf("past its leash the bramble turns back: prey %q", c.Prey)
	}
	from := c.Pos
	for i := 0; i < 10; i++ {
		turn(d, c)
	}
	if c.Pos.X <= from.X {
		t.Fatalf("it should walk home, from %v to %v", from, c.Pos)
	}
}

func TestWayAroundTheWall(t *testing.T) {
	// A long wall with a gap at the bottom: the beetle walks around it.
	m := testMap(t,
		"..........",
		".@...#....",
		".....#....",
		".....#....",
		".....#....",
		"..........",
	)
	d := joined(t, m, "ana")
	c, _ := d.spawn("scarabee-galet", Point{8, 1}, false)
	spot(d, c, "ana")
	c.calmUntil = 0
	for i := 0; i < 30 && len(c.Warn) == 0; i++ {
		turn(d, c)
		if c.Prey == "" {
			spot(d, c, "ana") // keep it on her for the test, even out of sight
		}
	}
	if len(c.Warn) == 0 || c.Pos.X > 4 {
		t.Fatalf("the beetle should find its way around the wall, it is at %v", c.Pos)
	}
}

func TestBlockedWayStillGetsCloser(t *testing.T) {
	// Ana is across the water: the walker comes to the shore and waits there.
	m := testMap(t,
		".@~......",
		"..~......",
		"..~......",
	)
	d := joined(t, m, "ana")
	c, _ := d.spawn("loup-ronce", Point{8, 1}, false)
	spot(d, c, "ana")
	for i := 0; i < 15; i++ {
		c.Warn = nil
		turn(d, c)
		spot(d, c, "ana")
	}
	if c.Pos.X != 3 {
		t.Fatalf("the wolf should wait on the shore, it is at %v", c.Pos)
	}
}

func TestCreaturesStrollAroundTheirDen(t *testing.T) {
	m := testMap(t,
		"@...................",
		"....................",
		"....................",
		"....................",
		"....................",
		"....................",
		"....................",
		"....................",
		"....................",
	)
	d := joined(t, m, "ana")
	c, _ := d.spawn("chevre-lichen", Point{14, 5}, false)
	c.Fauna = true
	r := d.content.Combat.Roam
	moved := 0
	for i := 0; i < 200; i++ {
		before := c.Pos
		turn(d, c)
		if c.Pos != before {
			moved++
		}
		if cheb(c.Pos, c.Den) > r+1 {
			t.Fatalf("the goat strayed to %v, its den is %v", c.Pos, c.Den)
		}
	}
	if moved < 15 {
		t.Fatalf("the goat should stroll about, it moved %d times", moved)
	}
}

func TestFollowerWalksBehindNotInTheWay(t *testing.T) {
	m := testMap(t,
		"....................",
		".@..................",
		"....................",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	owl := tameAt(t, d, "hibou-lanterne", Point{2, 2}, ana)
	s := &steps{t0}
	// Walk right fast, much faster than the combat clock: the owl keeps up behind.
	for i := 0; i < 12; i++ {
		if r := d.Move("ana", protocol.Right, s.now.Add(time.Duration(i+1)*150*time.Millisecond)); !r.OK {
			t.Fatalf("step %d: %+v", i, r)
		}
		if cheb(owl.Pos, ana.Pos) > 2 {
			t.Fatalf("step %d: owl at %v fell behind ana at %v", i, owl.Pos, ana.Pos)
		}
		if owl.Pos.X > ana.Pos.X {
			t.Fatalf("step %d: owl at %v is ahead of ana at %v", i, owl.Pos, ana.Pos)
		}
	}
	// Turning back into it: they swap places, ana is never stopped.
	ana.Pos, ana.Facing = Point{10, 1}, protocol.Left
	owl.Pos = Point{9, 1}
	if r := d.Move("ana", protocol.Left, s.now.Add(time.Minute)); !r.OK || ana.Pos != (Point{9, 1}) || owl.Pos != (Point{10, 1}) {
		t.Fatalf("swap: %+v, ana %v, owl %v", r, ana.Pos, owl.Pos)
	}
}

func TestSomeoneElsesPetSwapsToo(t *testing.T) {
	m := testMap(t, ".@...", ".....")
	d := joined(t, m, "ana", "bob")
	ana, bob := d.Player("ana"), d.Player("bob")
	ana.Pos, bob.Pos = Point{0, 0}, Point{4, 1}
	wolf := tameAt(t, d, "loup-ronce", Point{1, 0}, bob)
	still(wolf)
	if r := d.Move("ana", protocol.Right, t0.Add(time.Second)); !r.OK || ana.Pos != (Point{1, 0}) || wolf.Pos != (Point{0, 0}) {
		t.Fatalf("ana should step past bob's wolf: %+v, wolf %v", r, wolf.Pos)
	}
}

func TestHungerIsShownAndComesBack(t *testing.T) {
	m := testMap(t, ".@.", "...")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	goat := tameAt(t, d, "chevre-lichen", Point{2, 0}, ana)
	still(goat)
	ana.Facing = protocol.Right
	ana.Bag["ble"] = 2
	if v := d.creatureView(goat); v.Sated {
		t.Fatal("a goat that never ate is hungry")
	}
	if r := d.Use("ana", "ble", t0.Add(time.Second)); !r.OK {
		t.Fatalf("feed: %+v", r)
	}
	v := d.creatureView(goat)
	want := int(d.minutes+float64(d.content.Taming.AppetiteMins)) % minutesPerDay
	if !v.Sated || v.SatedUntil != want {
		t.Fatalf("sated %v until %d, want until %d", v.Sated, v.SatedUntil, want)
	}
	if len(d.hungerBack()) != 0 {
		t.Fatal("not hungry yet")
	}
	d.minutes += float64(d.content.Taming.AppetiteMins)
	if len(d.hungerBack()) != 1 || d.creatureView(goat).Sated {
		t.Fatal("players should be told the goat is hungry again")
	}
	if len(d.hungerBack()) != 0 {
		t.Fatal("told once")
	}
}

func TestHittingACreatureMakesItHuntYou(t *testing.T) {
	m := testMap(t,
		".@.T.....",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	c, _ := d.spawn("ronceau", Point{2, 0}, false)
	still(c)
	ana.Facing = protocol.Right
	d.Use("ana", "hache", t0.Add(time.Second))
	if c.Prey != "ana" {
		t.Fatal("hit, the bramble goes after ana")
	}
}
