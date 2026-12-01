package world

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// wild puts a tamable wild creature at at; it does not move on its own.
func wild(d *Domain, kind string, at Point) *Creature {
	c, _ := d.spawn(kind, at, false)
	c.Fauna = true
	still(c)
	return c
}

// giveCard puts a captured creature of that kind in p's first free card.
func giveCard(t *testing.T, d *Domain, p *Player, kind string) int {
	t.Helper()
	slot := d.freeCard(p)
	if slot < 0 {
		t.Fatal("no free card")
	}
	p.Cards[slot] = &Card{Kind: kind, HP: d.content.Creatures[kind].HP + p.mod(ModPetHP)}
	return slot
}

// summonCard brings the creature of slot out and returns it.
func summonCard(t *testing.T, d *Domain, p *Player, slot int, now time.Time) *Creature {
	t.Helper()
	p.readyAt = time.Time{}
	if r := d.Card(p.ID, slot, protocol.CardSummon, now); !r.OK {
		t.Fatalf("summon %d: %+v", slot, r)
	}
	c := d.outCreature(p, slot)
	if c == nil {
		t.Fatal("nothing came out")
	}
	return c
}

// tameAt gives p a card of that kind and summons its creature at at.
func tameAt(t *testing.T, d *Domain, kind string, at Point, p *Player) *Creature {
	t.Helper()
	c := summonCard(t, d, p, giveCard(t, d, p, kind), t0)
	c.Pos = at
	p.readyAt = time.Time{}
	return c
}

// habitat builds kind with its top-left corner at at.
func habitat(d *Domain, kind string, at Point) *Building {
	def := d.content.Buildings[kind]
	b := &Building{Kind: kind, At: at, W: def.W, H: def.H}
	d.addBuilding(b)
	return b
}

// hasNotice reports whether events tell to a notice with that code.
func hasNotice(events []Event, code string) bool {
	for _, e := range events {
		if n, ok := e.Msg.(protocol.Notice); ok && n.Code == code {
			return true
		}
	}
	return false
}

// walk moves p n times in dir, letting time pass between steps.
func walk(d *Domain, p *Player, dir string, n int, s *steps) {
	for i := 0; i < n; i++ {
		p.readyAt = time.Time{}
		d.Move(p.ID, dir, s.next())
	}
}

func TestGoatTamingSteps(t *testing.T) {
	m := testMap(t,
		"................",
		".@..............",
		"................",
		"................",
		"~~~~~~~~~~~~~~~~",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	goat := wild(d, "chevre-lichen", Point{2, 1})
	ana.Facing = protocol.Right
	ana.Bag["ble"] = 10
	s := &steps{t0}

	// Nothing to capture yet, and walking does not count before the first meal.
	r := d.Use("ana", "", s.next())
	if goat.Step != 0 || !hasNotice(r.Events, protocol.NoticeNotYet) {
		t.Fatalf("not yet: %+v", r)
	}
	// 1. Feed it: it follows ana from now on.
	ana.readyAt = time.Time{}
	r = d.Use("ana", "ble", s.next())
	if !r.OK || goat.Step != 1 || goat.Tamer != "ana" || ana.Bag["ble"] != 9 || !hasNotice(r.Events, protocol.NoticeStep) {
		t.Fatalf("feed: %+v, step %d", r, goat.Step)
	}
	// A second meal is not what it wants now: walking is.
	ana.readyAt = time.Time{}
	r = d.Use("ana", "ble", s.next())
	if goat.Step != 1 || ana.Bag["ble"] != 9 || !hasNotice(r.Events, protocol.NoticeNotYet) {
		t.Fatalf("walk first: %+v", r)
	}
	// 2. Walk 10 tiles with it.
	walk(d, ana, protocol.Right, 9, s)
	if goat.Step != 1 || goat.Walked != 9 {
		t.Fatalf("9 tiles: step %d walked %d, goat %v ana %v", goat.Step, goat.Walked, goat.Pos, ana.Pos)
	}
	walk(d, ana, protocol.Left, 1, s)
	if goat.Step != 2 {
		t.Fatalf("10 tiles: step %d walked %d", goat.Step, goat.Walked)
	}
	// 3. Feed it again.
	ana.Facing = dirTo(ana.Pos, goat.Pos)
	if cheb(ana.Pos, goat.Pos) != 1 || (ana.Pos.X != goat.Pos.X && ana.Pos.Y != goat.Pos.Y) {
		ana.Pos = goat.Pos.Step(protocol.Up)
		ana.Facing = protocol.Down
	}
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "ble", s.next()); goat.Step != 3 {
		t.Fatalf("second meal: %+v", r)
	}
	// 4. Bring it to the river.
	walk(d, ana, protocol.Down, 3, s)
	if goat.Step != 4 {
		t.Fatalf("it should have drunk: step %d, goat %v", goat.Step, goat.Pos)
	}
	// Capture it into the first card.
	ana.Facing = dirTo(ana.Pos, goat.Pos)
	if cheb(ana.Pos, goat.Pos) != 1 || (ana.Pos.X != goat.Pos.X && ana.Pos.Y != goat.Pos.Y) {
		ana.Pos = goat.Pos.Step(protocol.Left)
		ana.Facing = protocol.Right
	}
	ana.readyAt = time.Time{}
	r = d.Use("ana", "", s.next())
	if !hasNotice(r.Events, protocol.NoticeCaptured) || ana.Cards[0] == nil || ana.Cards[0].Kind != "chevre-lichen" || d.creatures[goat.ID] != nil {
		t.Fatalf("capture: %+v, cards %+v", r, ana.Cards)
	}
}

func TestHittingACalmCreatureForgetsItsSteps(t *testing.T) {
	d := joined(t, testMap(t, ".@...."), "ana")
	ana := d.Player("ana")
	goat := wild(d, "chevre-lichen", Point{2, 0})
	goat.Step, goat.Tamer = 2, "ana"
	ana.Facing = protocol.Right
	r := d.Use("ana", "faux", t0.Add(time.Second))
	if !r.OK || goat.Step != 0 || goat.Tamer != "" || !hasNotice(r.Events, protocol.NoticeScared) {
		t.Fatalf("hit: %+v, step %d", r, goat.Step)
	}
}

func TestWolfMustGiveInFirst(t *testing.T) {
	m := testMap(t,
		"........",
		".@......",
		"........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	wolf := wild(d, "loup-ronce", Point{2, 1})
	ana.Facing = protocol.Right
	ana.Bag["ration"] = 5
	ana.Bag["navet"] = 5
	if !d.engaged(ana) {
		t.Fatal("a wild wolf is hostile")
	}
	s := &steps{t0}
	ana.HP = 3
	d.Use("ana", "ration", s.next())
	if wolf.Step != 0 || wolf.Tamer != "" {
		t.Fatal("a fighting wolf takes no food")
	}
	ana.HP = d.maxHP(ana)
	ana.turnAt = d.ct
	r := d.Use("ana", "hache", s.next())
	if !r.OK || !wolf.Submissive || wolf.HP <= 0 || wolf.Step != 1 || wolf.Tamer != "ana" || !hasNotice(r.Events, protocol.NoticeSubdued) {
		t.Fatalf("one axe blow should subdue it: hp %d step %d, %+v", wolf.HP, wolf.Step, r)
	}
	if d.engaged(ana) {
		t.Fatal("a subdued wolf no longer fights")
	}
	// The axe knocked it back a tile: step up to it. Only a ration will do.
	ana.Pos = wolf.Pos.Step(protocol.Left)
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "navet", s.next()); wolf.Step != 1 || !hasNotice(r.Events, protocol.NoticeNotYet) {
		t.Fatalf("a turnip is not a ration: %+v", r)
	}
	ana.readyAt = time.Time{}
	if d.Use("ana", "ration", s.next()); wolf.Step != 2 {
		t.Fatalf("ration: step %d", wolf.Step)
	}
	// Hit again, it stays subdued but must be fed again.
	ana.readyAt = time.Time{}
	ana.turnAt = d.ct
	d.Use("ana", "faux", s.next())
	if !wolf.Submissive || wolf.Step != 1 {
		t.Fatalf("hit: submissive %v step %d", wolf.Submissive, wolf.Step)
	}
}

func TestCardsFull(t *testing.T) {
	d := joined(t, testMap(t, ".@...."), "ana")
	ana := d.Player("ana")
	if len(ana.Cards) != 5 {
		t.Fatalf("slots = %d", len(ana.Cards))
	}
	for i := 0; i < 5; i++ {
		giveCard(t, d, ana, "hibou-lanterne")
	}
	goat := wild(d, "chevre-lichen", Point{2, 0})
	goat.Step, goat.Tamer = len(d.cdef(goat).Taming.Steps), "ana"
	ana.Facing = protocol.Right
	r := d.Use("ana", "", t0.Add(time.Second))
	if !hasNotice(r.Events, protocol.NoticeNoCard) || d.creatures[goat.ID] == nil {
		t.Fatalf("no free card: %+v", r)
	}
	// Releasing one frees a slot.
	if r := d.Card("ana", 2, protocol.CardRelease, t0.Add(2*time.Second)); !r.OK || ana.Cards[2] != nil {
		t.Fatalf("release: %+v", r)
	}
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "", t0.Add(3*time.Second)); !hasNotice(r.Events, protocol.NoticeCaptured) || ana.Cards[2].Kind != "chevre-lichen" {
		t.Fatalf("capture into the freed slot: %+v", r)
	}
}

func TestOnlyOneSummonedAtATime(t *testing.T) {
	d := joined(t, testMap(t, "......", ".@....", "......"), "ana")
	ana := d.Player("ana")
	owl := giveCard(t, d, ana, "hibou-lanterne")
	wolf := giveCard(t, d, ana, "loup-ronce")
	s := &steps{t0}
	o := summonCard(t, d, ana, owl, s.next())
	if o.Mode != protocol.ModeFollow || cheb(o.Pos, ana.Pos) > 2 || ana.Cards[owl].Out != protocol.ModeFollow {
		t.Fatalf("owl out: %+v", o)
	}
	w := summonCard(t, d, ana, wolf, s.next())
	if d.creatures[o.ID] != nil || ana.Cards[owl].Out != "" || w.Kind != "loup-ronce" {
		t.Fatal("summoning the wolf sends the owl back")
	}
	// Summoning it again sends it back.
	ana.readyAt = time.Time{}
	d.Card("ana", wolf, protocol.CardSummon, s.next())
	if d.creatures[w.ID] != nil || d.summoned(ana) != nil {
		t.Fatal("the wolf should be back in its card")
	}
	// An empty slot does nothing.
	ana.readyAt = time.Time{}
	if r := d.Card("ana", 4, protocol.CardSummon, s.next()); r.OK {
		t.Fatal("empty slot")
	}
}

func TestOwlFollowsAndFights(t *testing.T) {
	m := testMap(t,
		"..............",
		".@............",
		"..............",
		"..............",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	s := &steps{t0}
	owl := summonCard(t, d, ana, giveCard(t, d, ana, "hibou-lanterne"), s.next())
	// Walk away: the owl keeps up.
	for i := 0; i < 5; i++ {
		d.Move("ana", protocol.Right, s.next())
		d.Tick(s.now.Add(600 * time.Millisecond))
		d.Tick(s.now.Add(1200 * time.Millisecond))
	}
	if cheb(owl.Pos, ana.Pos) > 2 {
		t.Fatalf("owl at %v, ana at %v", owl.Pos, ana.Pos)
	}
	// Walking into it swaps places.
	ana.Facing = dirTo(ana.Pos, owl.Pos)
	if cheb(owl.Pos, ana.Pos) == 1 && (owl.Pos.X == ana.Pos.X || owl.Pos.Y == ana.Pos.Y) {
		from := ana.Pos
		if r := d.Move("ana", ana.Facing, s.next()); !r.OK || owl.Pos != from {
			t.Fatalf("swap: %+v, owl %v", r, owl.Pos)
		}
	}
	// A crow comes: the owl goes for it and the player gets the loot.
	crow, _ := d.spawn("corbeau-voleur", Point{ana.Pos.X + 3, ana.Pos.Y}, false)
	still(crow)
	spot(d, crow, "ana")
	ana.Bag = map[string]int{}
	for i := 0; i < 30 && d.creatures[crow.ID] != nil; i++ {
		d.Wait("ana", s.next())
	}
	if d.creatures[crow.ID] != nil {
		t.Fatalf("the owl should kill the crow, crow hp %d", crow.HP)
	}
	if ana.Bag["plume-noire"] == 0 {
		t.Fatal("the loot goes to the owl's player")
	}
	// The player's own swings never touch it.
	ana.Facing = dirTo(ana.Pos, owl.Pos)
	hp := owl.HP
	d.Use("ana", "faux", s.next())
	if owl.HP != hp {
		t.Fatal("ana hit her own owl")
	}
}

func TestGoatInstalledInItsPenGivesMilk(t *testing.T) {
	m := testMap(t,
		"........",
		".@......",
		"........",
		"........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	pen := habitat(d, "enclos", Point{5, 1})
	s := &steps{t0}
	slot := giveCard(t, d, ana, "chevre-lichen")
	goat := summonCard(t, d, ana, slot, s.next())
	// E on the pen with the goat out: it settles there.
	ana.Pos, ana.Facing = Point{4, 1}, protocol.Right
	r := d.Use("ana", "", s.next())
	if goat.Mode != protocol.ModeHome || goat.Home != pen.ID || ana.Cards[slot].Out != protocol.ModeHome || !hasNotice(r.Events, protocol.NoticeHomed) {
		t.Fatalf("install: %+v, %+v", r, goat)
	}
	if d.summoned(ana) != nil || cheb(goat.Pos, Point{5, 1}) > 2 {
		t.Fatalf("the goat stays by its pen, at %v", goat.Pos)
	}
	// Fed today, it leaves milk in the pen the next morning.
	ana.Bag["ble"] = 3
	ana.Pos, ana.Facing = goat.Pos.Step(protocol.Left), protocol.Right
	if d.creatureAt(ana.Pos) != nil || !d.Walkable(ana.Pos) {
		ana.Pos, ana.Facing = goat.Pos.Step(protocol.Right), protocol.Left
	}
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "ble", s.next()); !r.OK || !goat.Fed {
		t.Fatalf("feed the goat: %+v", r)
	}
	d.morning(s.next(), false)
	if pen.Ready != 1 {
		t.Fatalf("milk in the pen = %d", pen.Ready)
	}
	d.morning(s.next(), false)
	if pen.Ready != 1 {
		t.Fatal("not fed yesterday: no milk")
	}
	// Collect it.
	ana.Pos, ana.Facing = Point{5, 0}, protocol.Down
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "houe", s.next()); !r.OK || ana.Bag["lait-de-chevre"] != 1 || pen.Ready != 0 {
		t.Fatalf("collect: %+v, milk %d", r, ana.Bag["lait-de-chevre"])
	}
	// Summoning it takes it out of the pen.
	g := summonCard(t, d, ana, slot, s.next())
	if g != goat || goat.Mode != protocol.ModeFollow || goat.Home != 0 || d.resident(pen) != nil {
		t.Fatalf("summoned from the pen: %+v", goat)
	}
}

func TestGuardWolfDefendsItsDen(t *testing.T) {
	m := testMap(t,
		"ff..........",
		"ff..........",
		"ff..........",
		"ff.......@B.",
		"ff..........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	den := habitat(d, "taniere", Point{5, 1})
	slot := giveCard(t, d, ana, "loup-ronce")
	d.installSaved(ana, slot, den.ID)
	wolf := d.outCreature(ana, slot)
	if wolf == nil || wolf.Home != den.ID {
		t.Fatal("wolf not installed")
	}
	pest, _ := d.spawn("corbeau-voleur", Point{3, 1}, true)
	s := &steps{t0}
	for i := 0; i < 80 && d.creatures[pest.ID] != nil; i++ {
		d.Tick(s.next())
	}
	if d.creatures[pest.ID] != nil {
		t.Fatalf("the wolf should guard its den: pest at %v hp %d, wolf at %v", pest.Pos, pest.HP, wolf.Pos)
	}
}

func TestWornOutSummonGoesBackToItsCard(t *testing.T) {
	m := testMap(t, "..........", ".@.......B", "..........")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	s := &steps{t0}
	slot := giveCard(t, d, ana, "hibou-lanterne")
	owl := summonCard(t, d, ana, slot, s.next())
	events := d.hurtPet(owl, 100)
	card := ana.Cards[slot]
	if d.creatures[owl.ID] != nil || !card.Resting || card.Out != "" || !hasNotice(events, protocol.NoticeTired) {
		t.Fatalf("worn out: %+v", card)
	}
	ana.readyAt = time.Time{}
	if r := d.Card("ana", slot, protocol.CardSummon, s.next()); r.OK || r.Reason != ReasonTired {
		t.Fatalf("it rests until morning: %+v", r)
	}
	d.morning(s.next(), false)
	if card.Resting || card.HP != d.content.Creatures["hibou-lanterne"].HP {
		t.Fatalf("rested by morning: %+v", card)
	}
}

func TestCardsKeptOnKnockOut(t *testing.T) {
	m := testMap(t, "..........", ".@.......B", "..........")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	slot := giveCard(t, d, ana, "hibou-lanterne")
	summonCard(t, d, ana, slot, t0.Add(time.Second))
	d.knockOut(ana)
	if ana.Cards[slot] == nil || ana.Cards[slot].Out != "" || d.summoned(ana) != nil {
		t.Fatalf("the card stays, its creature goes back in: %+v", ana.Cards[slot])
	}
}

// runFor lets the world run for n real seconds, a tick every 250 ms.
func runFor(d *Domain, s *steps, n int) {
	for i := 0; i < 4*n; i++ {
		s.now = s.now.Add(250 * time.Millisecond)
		d.Tick(s.now)
	}
}

func TestSummonedCreatureTakesTheJobOver(t *testing.T) {
	m := testMap(t,
		"..........",
		".@........",
		"..........",
		"..........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	s := &steps{t0}
	// A row of tilled plots: ana waters one, the owl goes on with the rest.
	for x := 3; x <= 5; x++ {
		for y := 0; y <= 2; y++ {
			d.plots[Point{x, y}] = &Plot{At: Point{x, y}, State: protocol.PlotTilled}
		}
	}
	owl := summonCard(t, d, ana, giveCard(t, d, ana, "hibou-lanterne"), s.next())
	ana.Pos, ana.Facing = Point{2, 1}, protocol.Right
	water := ana.Water
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "arrosoir", s.next()); !r.OK || owl.job == nil || owl.job.kind != MimicWater {
		t.Fatalf("water: %+v", r)
	}
	runFor(d, s, 20)
	watered := 0
	for _, p := range d.plots {
		if p.Watered {
			watered++
		}
	}
	if watered != 1+mimicRepeats || ana.Water != water-1 || owl.job != nil {
		t.Fatalf("watered %d plots, can %d, job %+v", watered, ana.Water, owl.job)
	}
	// It sows too, with ana's seeds, but does not till: not one of its actions.
	ana.Bag["graine-navet"] = 10
	ana.Pos, ana.Facing = Point{2, 0}, protocol.Right
	ana.readyAt = time.Time{}
	d.Use("ana", "graine-navet", s.next())
	runFor(d, s, 20)
	if ana.Bag["graine-navet"] != 10-1-mimicRepeats {
		t.Fatalf("seeds left %d", ana.Bag["graine-navet"])
	}
	ana.Facing = protocol.Up
	ana.Pos = Point{1, 3}
	ana.readyAt = time.Time{}
	if d.Use("ana", "houe", s.next()); owl.job != nil {
		t.Fatal("the owl does not till")
	}
}

func TestGoatMowsAround(t *testing.T) {
	m := testMap(t,
		"........",
		".@.hhh..",
		"....h...",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	s := &steps{t0}
	summonCard(t, d, ana, giveCard(t, d, ana, "chevre-lichen"), s.next())
	ana.Pos, ana.Facing = Point{2, 1}, protocol.Right
	ana.Bag = map[string]int{}
	ana.readyAt = time.Time{}
	if r := d.Use("ana", "faux", s.next()); !r.OK {
		t.Fatalf("mow: %+v", r)
	}
	runFor(d, s, 20)
	for _, at := range []Point{{3, 1}, {4, 1}, {5, 1}, {4, 2}} {
		if r := d.resAt[at]; r != nil && !r.Depleted {
			t.Fatalf("tuft at %v still standing", at)
		}
	}
	if ana.Bag["fibre"] < 4 {
		t.Fatalf("the fibre goes to ana: %v", ana.Bag)
	}
}

func TestTamingWalkerFollowsAndOwlStaysAtDawn(t *testing.T) {
	m := testMap(t,
		"ffff..........",
		"ffff..........",
		"ffff.......@B.",
		"ffff..........",
	)
	c := testContent(t)
	c.Fauna = []FaunaSpawn{{"chevre-lichen", 1}, {"loup-ronce", 1}, {"hibou-lanterne", 1}}
	d := NewDomain(m, c, 1)
	d.Join("ana", "ana", t0)
	kinds := func() map[string]int {
		out := map[string]int{}
		for _, cr := range d.creatures {
			out[cr.Kind]++
		}
		return out
	}
	if k := kinds(); k["chevre-lichen"] != 1 || k["loup-ronce"] != 1 || k["hibou-lanterne"] != 0 {
		t.Fatalf("by day: %v", k)
	}
	d.minutes = float64(d.Day()-1)*minutesPerDay + 18*60 + 5
	d.Tick(t0)
	if k := kinds(); k["hibou-lanterne"] != 1 {
		t.Fatalf("at night the owl comes out: %v", k)
	}
	d.sleepThrough(t0)
	if k := kinds(); k["hibou-lanterne"] != 0 {
		t.Fatalf("at dawn the wild owl leaves: %v", k)
	}
}

func TestCardsSavedAndOldPetsBecomeCards(t *testing.T) {
	m := testMap(t,
		"..........",
		".@........",
		"..........",
	)
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	pen := habitat(d, "enclos", Point{6, 0})
	goat := giveCard(t, d, ana, "chevre-lichen")
	d.installSaved(ana, goat, pen.ID)
	d.outCreature(ana, goat).Fed = true
	owl := giveCard(t, d, ana, "hibou-lanterne")
	summonCard(t, d, ana, owl, t0.Add(time.Second))
	snap, _ := d.Snapshot(t0.Add(2 * time.Second))
	raw, _ := json.Marshal(snap)
	var back Snapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	d2 := NewDomain(m, testContent(t), 3)
	d2.Restore(&back)
	a2 := d2.Player("ana")
	g := d2.outCreature(a2, goat)
	if g == nil || g.Home != pen.ID || !g.Fed || a2.Cards[owl] == nil || a2.Cards[owl].Out != "" || d2.outCreature(a2, owl) != nil {
		t.Fatalf("restored cards: %+v %+v", a2.Cards, g)
	}

	// A save from before the cards: its tamed creatures become cards.
	old := back
	old.Players = []PlayerState{{ID: "bob", Name: "bob", X: 1, Y: 1, Facing: protocol.Down}}
	old.Domain.Pets = []PetState{
		{Kind: "chevre-lichen", Owner: "bob", Mode: protocol.ModeHome, Home: pen.ID, HP: 6, Fed: true, X: 6, Y: 2},
		{Kind: "hibou-lanterne", Owner: "bob", Mode: protocol.ModeFollow, HP: 5, X: 2, Y: 1},
	}
	d3 := NewDomain(m, testContent(t), 3)
	d3.Restore(&old)
	bob := d3.Player("bob")
	if bob.Cards[0] == nil || bob.Cards[0].Kind != "chevre-lichen" || bob.Cards[0].Out != protocol.ModeHome ||
		bob.Cards[1] == nil || bob.Cards[1].Kind != "hibou-lanterne" || bob.Cards[1].Out != "" {
		t.Fatalf("old pets: %+v %+v", bob.Cards[0], bob.Cards[1])
	}
	if g := d3.outCreature(bob, 0); g == nil || g.Home != pen.ID {
		t.Fatal("the goat stays in its pen")
	}
}
