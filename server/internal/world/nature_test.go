package world

import (
	"strings"
	"testing"
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// meadow is a square of seeding ground with the spawn in a corner, far
// enough from the middle for seeds to fall there.
func meadow(t *testing.T, n int, center rune) *Map {
	t.Helper()
	rows := make([]string, n)
	for y := range rows {
		row := []rune(strings.Repeat(",", n))
		if y == 0 {
			row[0] = '@'
		}
		if y == n/2 {
			row[n/2] = center
		}
		rows[y] = string(row)
	}
	return testMap(t, rows...)
}

// onlySpreading leaves one species seeding itself, surely, and nothing
// coming up at random.
func onlySpreading(c *Content, kind string, cap int) {
	for k, def := range c.Nature {
		def.Wild = 0
		def.Spread = 0
		if k == kind {
			def.Spread, def.Cap = 1, cap
		}
	}
}

func wildNodes(d *Domain) []*ResourceNode {
	var out []*ResourceNode
	for _, r := range d.resources {
		if r.Wild() && !r.Removed {
			out = append(out, r)
		}
	}
	return out
}

func TestNatureSeedsNextToItsOwnKind(t *testing.T) {
	m := meadow(t, 13, 'T')
	c := testContent(t)
	onlySpreading(c, "arbre", 100)
	d := NewDomain(m, c, 3)
	parent := d.resAt[Point{6, 6}]

	ev := d.spreadNature()
	kids := wildNodes(d)
	if len(kids) != 1 || count[protocol.Resource](ev) != 1 {
		t.Fatalf("one seedling expected, got %d (%d events)", len(kids), len(ev))
	}
	kid := kids[0]
	if kid.Kind != "arbre" || kid.Stage != 0 || cheb(kid.At, parent.At) > c.Nature["arbre"].Radius {
		t.Fatalf("seedling %+v should be a young oak near its parent", kid)
	}
	if kid.blocks() || !d.Walkable(kid.At) {
		t.Fatal("a seedling can be walked over")
	}
	// A seedling does not seed: only grown plants do.
	d.spreadNature()
	if got := len(wildNodes(d)); got != 2 {
		t.Fatalf("after two mornings: %d seedlings, want 2", got)
	}
}

func TestNatureStopsAtItsCap(t *testing.T) {
	m := meadow(t, 13, 'T')
	c := testContent(t)
	onlySpreading(c, "arbre", 4)
	d := NewDomain(m, c, 3)
	for i := 0; i < 30; i++ {
		d.minutes += minutesPerDay
		d.growNature()
		d.spreadNature()
	}
	n := 0
	for _, r := range d.resources {
		if r.Kind == "arbre" && !r.Removed {
			n++
		}
	}
	if n != 4 {
		t.Fatalf("%d oaks, the cap is 4", n)
	}
}

func TestNatureKeepsOffTheDomainAndTheFields(t *testing.T) {
	m := meadow(t, 13, 'T')
	c := testContent(t)
	onlySpreading(c, "arbre", 1000)
	d := NewDomain(m, c, 5)
	// The west half belongs to the domain; a field lies to the east.
	for y := 0; y < m.Height; y++ {
		for x := 0; x < 6; x++ {
			d.claim[y*m.Width+x] = true
		}
	}
	field := Point{9, 6}
	d.plots[field] = &Plot{At: field, State: protocol.PlotTilled}
	for i := 0; i < 40; i++ {
		d.minutes += minutesPerDay
		d.growNature()
		d.spreadNature()
	}
	if len(wildNodes(d)) == 0 {
		t.Fatal("nothing grew")
	}
	for _, r := range wildNodes(d) {
		if d.Claimed(r.At) {
			t.Fatalf("%v grew inside the domain", r.At)
		}
		if cheb(r.At, field) <= 1 {
			t.Fatalf("%v grew against the field", r.At)
		}
	}
}

func TestSeedlingGrowsThroughItsStages(t *testing.T) {
	m := testMap(t, "@g.")
	d := joined(t, m, "ana")
	r := d.resAt[Point{1, 0}]
	def := d.content.Nature["arbre"]
	if r.Stage != 0 || r.Mature() {
		t.Fatalf("map seedling: %+v", r)
	}
	now := t0
	var stages []int
	for h := 0.0; h < def.Stages[0]+def.Stages[1]+def.Stages[2]+2; h++ {
		now = t0.Add(gameHours(d.content, h, true))
		if len(d.Tick(now)) > 0 && (len(stages) == 0 || stages[len(stages)-1] != r.Stage) {
			stages = append(stages, r.Stage)
		}
		if r.Stage < def.BlocksFrom && !d.Walkable(r.At) {
			t.Fatalf("stage %d should not block", r.Stage)
		}
	}
	if !r.Mature() || d.Walkable(r.At) {
		t.Fatalf("the oak should be grown and solid: %+v (stages seen %v)", r, stages)
	}
}

func TestYoungPlantsComeOutWhole(t *testing.T) {
	m := testMap(t, "@y", "g.")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	d.Move("ana", protocol.Right, t0) // faces the young oak
	if d.Walkable(Point{1, 0}) {
		t.Fatal("a young oak blocks")
	}
	if r := d.Use("ana", "hache", t0.Add(time.Second)); !r.OK {
		t.Fatalf("cut a young oak: %+v", r)
	}
	if d.resAt[Point{1, 0}] != nil || ana.Bag["bois"] != 1 {
		t.Fatalf("one blow pulls a young oak out for one wood: bag %v", ana.Bag)
	}
	d.Face("ana", protocol.Down, t0.Add(2*time.Second))
	if r := d.Use("ana", "faux", t0.Add(3*time.Second)); !r.OK {
		t.Fatalf("scythe a seedling: %+v", r)
	}
	if d.resAt[Point{0, 1}] != nil || ana.Bag["fibre"] != 1 {
		t.Fatalf("the scythe cuts a seedling for a fibre: bag %v", ana.Bag)
	}
}

func TestPickingBerriesAndMushrooms(t *testing.T) {
	m := testMap(t, "@b", "m.")
	d := joined(t, m, "ana")
	ana := d.Player("ana")
	bush := d.resAt[Point{1, 0}]
	def := d.content.Nature["buisson-baies"]

	d.Move("ana", protocol.Right, t0)
	// Picked by hand, whatever is held, even the axe that could clear it.
	if r := d.Use("ana", "hache", t0.Add(time.Second)); !r.OK {
		t.Fatalf("pick berries: %+v", r)
	}
	if ana.Bag["baies"] != def.Amount || !bush.Depleted || d.Walkable(bush.At) {
		t.Fatalf("berries in the bag and a bare bush left standing: bag %v, bush %+v", ana.Bag, bush)
	}
	if r := d.Use("ana", "", t0.Add(2*time.Second)); r.OK {
		t.Fatal("a bare bush has nothing to pick")
	}
	// The berries come back in game time.
	d.Tick(t0.Add(gameHours(d.content, def.Regrow+1, true)))
	if !bush.Mature() {
		t.Fatalf("berries should be back: %+v", bush)
	}

	d.Face("ana", protocol.Down, t0.Add(3*time.Second))
	later := t0.Add(gameHours(d.content, def.Regrow+1, true))
	if r := d.Use("ana", "", later.Add(time.Second)); !r.OK {
		t.Fatalf("pick mushrooms: %+v", r)
	}
	if ana.Bag["champignon"] != 1 || d.resAt[Point{0, 1}] != nil {
		t.Fatalf("picked mushrooms are gone: bag %v", ana.Bag)
	}

	// A bare bush comes out with the axe.
	d.Face("ana", protocol.Right, later.Add(2*time.Second))
	d.Use("ana", "", later.Add(3*time.Second))
	if r := d.Use("ana", "hache", later.Add(4*time.Second)); !r.OK || d.resAt[bush.At] != nil {
		t.Fatalf("clear a bare bush: %+v", r)
	}
}

func TestWildPlantsAreSavedAndRestored(t *testing.T) {
	m := meadow(t, 13, 'T')
	c := testContent(t)
	onlySpreading(c, "arbre", 100)
	d := NewDomain(m, c, 3)
	for i := 0; i < 5; i++ {
		d.spreadNature()
	}
	kids := wildNodes(d)
	if len(kids) == 0 {
		t.Fatal("nothing grew")
	}
	kids[0].Stage = 1
	snap, _ := d.Snapshot(t0)

	back := NewDomain(m, c, 3)
	back.Restore(snap)
	if got := len(wildNodes(back)); got != len(kids) {
		t.Fatalf("restored %d wild plants, want %d", got, len(kids))
	}
	r := back.resAt[kids[0].At]
	if r == nil || r.ID != kids[0].ID || r.Stage != 1 || r.GrowAt != kids[0].GrowAt {
		t.Fatalf("restored %+v, want %+v", r, kids[0])
	}
	back.spreadNature()
	for _, r := range wildNodes(back) {
		for _, k := range kids {
			if r.ID == k.ID && r.At != k.At {
				t.Fatalf("ID %d given twice", r.ID)
			}
		}
	}
}

func TestOldSaveStumpGrowsBackInGameTime(t *testing.T) {
	m := testMap(t, "@T.")
	c := testContent(t)
	d := NewDomain(m, c, 1)
	snap := &Snapshot{SavedAt: t0, Domain: DomainState{Minutes: d.minutes, Resources: []ResourceState{
		{ID: 2, Kind: "arbre", X: 1, Y: 0, Hits: 0, Depleted: true, RegrowAt: t0.Add(-time.Minute)},
	}}}
	d.Restore(snap)
	tree := d.resAt[Point{1, 0}]
	if !tree.Depleted || tree.GrowAt <= 0 {
		t.Fatalf("an old stump should be waiting to grow: %+v", tree)
	}
	d.Tick(t0.Add(time.Second))
	if tree.Depleted {
		t.Fatal("its real-time wait was over: it should sprout at once")
	}
}

func TestLegacyClaimKeepsItsPlace(t *testing.T) {
	rows := make([]string, legacyH+4)
	for y := range rows {
		rows[y] = strings.Repeat(".", legacyW+6)
	}
	rows[0] = "@" + rows[0][1:]
	m := testMap(t, rows...)
	d := NewDomain(m, testContent(t), 1)
	old := []byte(strings.Repeat("0", legacyW*legacyH))
	old[5*legacyW+40] = '1'
	d.restoreClaim(string(old))
	if !d.Claimed(Point{40, 5}) || d.Claimed(Point{(5*legacyW + 40) % m.Width, (5*legacyW + 40) / m.Width}) {
		t.Fatal("a claim saved on the 48 × 32 valley should stay on the same tiles")
	}
}

func TestSteleTellsItsStory(t *testing.T) {
	m := testMap(t, "@S")
	d := joined(t, m, "ana")
	if d.Walkable(Point{1, 0}) {
		t.Fatal("a stele stands in the way")
	}
	d.Move("ana", protocol.Right, t0)
	r := d.Use("ana", "", t0.Add(time.Second))
	if !r.OK || len(r.Events) == 0 {
		t.Fatalf("read the stele: %+v", r)
	}
	n, ok := r.Events[0].Msg.(protocol.Notice)
	if !ok || n.Code != protocol.NoticeLore || n.Arg != "Ici dort une racine." || r.Events[0].To != "ana" {
		t.Fatalf("lore notice: %+v", r.Events)
	}
}
