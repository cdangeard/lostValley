package world

import (
	"testing"
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// with gives p modifiers as if they came from nodes.
func with(p *Player, mods map[string]int) { p.mods = mods }

// The nodes of the first constellation, whose IDs live in saved games: every
// one must still be there, still linked to the heart the way it was.
func TestFirstConstellationKept(t *testing.T) {
	tree := testContent(t).Constellation
	taken := map[string]bool{}
	for _, r := range []string{"terre", "sylve", "lame", "forge"} {
		for _, s := range []string{"t1", "t2", "t3", "a1", "a2", "a3", "b1", "b2", "b3", "m1", "m2", "m3"} {
			taken[r+"-"+s] = true
		}
	}
	for _, b := range []string{"terre-sylve", "sylve-lame", "lame-forge", "forge-terre"} {
		for _, s := range []string{"1", "2", "3"} {
			taken["pont-"+b+"-"+s] = true
		}
	}
	for id := range taken {
		if tree.Node(id) == nil {
			t.Fatalf("node %s is gone: saved games would lose it", id)
		}
	}
	if reach := tree.connected(taken, ""); len(reach) != len(taken)+1 {
		t.Fatalf("%d of %d old nodes still linked", len(reach)-1, len(taken))
	}
}

func TestExtraStacks(t *testing.T) {
	d := joined(t, testMap(t, ".@.."), "ana")
	if d.extra(0) != 0 || d.extra(-5) != 0 || d.extra(200) != 2 {
		t.Fatal("whole hundreds are certain")
	}
	for i := 0; i < 50; i++ {
		if n := d.extra(130); n < 1 || n > 2 {
			t.Fatalf("130 %% gave %d", n)
		}
	}
}

func TestGlassBladeAndArmor(t *testing.T) {
	d := joined(t, testMap(t, ".@..."), "ana")
	ana := d.Player("ana")
	full := d.maxHP(ana)
	with(ana, map[string]int{ModGlassBlade: 1})
	if d.maxHP(ana) != full/2 {
		t.Fatalf("max health %d, want %d", d.maxHP(ana), full/2)
	}
	c, _ := d.spawn("scarabee-galet", Point{2, 0}, false)
	still(c)
	c.Armor, c.HP = 0, 50
	ana.Facing = protocol.Right
	d.Use("ana", "hache", t0.Add(time.Second))
	if dealt := 50 - c.HP; dealt != 2*d.content.Tools["hache"].Combat.Damage {
		t.Fatalf("dealt %d, want double", dealt)
	}
	with(ana, map[string]int{ModArmor: 1})
	ana.HP = 10
	d.hurt(ana, 3)
	d.hurt(ana, 1)
	if ana.HP != 7 {
		t.Fatalf("health %d, want 7: 3-1, then never under 1", ana.HP)
	}
}

func TestAmbushCritAndKillHeal(t *testing.T) {
	d := joined(t, testMap(t, ".@..."), "ana")
	ana := d.Player("ana")
	base := d.content.Tools["hache"].Combat.Damage
	c, _ := d.spawn("scarabee-galet", Point{2, 0}, false)
	c.Armor, c.HP = 0, 50
	with(ana, map[string]int{ModAmbush: 2})
	d.strikeCreature(ana, c, "hache", d.content.Tools["hache"].Combat)
	if 50-c.HP != base+2 {
		t.Fatalf("ambush dealt %d", 50-c.HP)
	}
	c.HP, c.Prey = 50, "ana"
	with(ana, map[string]int{ModAmbush: 2, ModCrit: 100})
	d.strikeCreature(ana, c, "hache", d.content.Tools["hache"].Combat)
	if 50-c.HP != 2*base {
		t.Fatalf("a hunting creature is not ambushed, a sure crit doubles: %d", 50-c.HP)
	}
	with(ana, map[string]int{ModKillHeal: 2})
	c.HP, ana.HP = 1, 5
	d.strikeCreature(ana, c, "hache", d.content.Tools["hache"].Combat)
	if ana.HP != 7 {
		t.Fatalf("health after a kill %d", ana.HP)
	}
}

func TestRelentless(t *testing.T) {
	d := joined(t, testMap(t, ".@..", "...."), "ana")
	ana := d.Player("ana")
	ana.Facing, ana.Energy = protocol.Down, 0
	if r := d.Use("ana", "houe", t0.Add(time.Second)); r.Reason != ReasonExhausted {
		t.Fatalf("no energy, no work: %+v", r)
	}
	with(ana, map[string]int{ModRelentless: 1})
	hp := ana.HP
	if r := d.Use("ana", "houe", t0.Add(2*time.Second)); !r.OK || ana.HP != hp-1 || ana.Energy != 0 {
		t.Fatalf("should cost one health: %+v, health %d", r, ana.HP)
	}
	ana.HP = 1
	ana.Facing = protocol.Right
	if r := d.Use("ana", "houe", t0.Add(3*time.Second)); r.Reason != ReasonExhausted {
		t.Fatalf("never the last point of health: %+v", r)
	}
}

func TestFieldTalents(t *testing.T) {
	d := joined(t, testMap(t, ".@..", "....", "...."), "ana")
	ana := d.Player("ana")
	ana.Facing = protocol.Down
	plot := func(x int, crop string, growth int) *Plot {
		p := &Plot{At: Point{x, 1}, State: protocol.PlotCrop, Crop: crop, Growth: growth, Sower: "ana"}
		d.plots[p.At] = p
		return p
	}
	a, b, c := plot(0, "citrouille", 0), plot(1, "citrouille", 0), plot(2, "citrouille", 0)
	with(ana, map[string]int{ModWideCan: 100})
	water := ana.Water
	if r := d.Use("ana", "arrosoir", t0.Add(time.Second)); !r.OK || !a.Watered || !b.Watered || !c.Watered || ana.Water != water-1 {
		t.Fatalf("Pluie fine should water three plots for one charge: %+v", r)
	}
	with(ana, map[string]int{ModGrowth: 100})
	d.growPlots()
	if a.Growth != 2 {
		t.Fatalf("growth %d, want 2 in a day", a.Growth)
	}
	with(ana, map[string]int{ModDryDays: 1})
	for i := 0; i < d.content.Plots.DryDaysToWither; i++ {
		d.growPlots()
	}
	if a.State != protocol.PlotCrop {
		t.Fatal("one dry day more should be fine")
	}
	d.growPlots()
	if a.State != protocol.PlotWithered {
		t.Fatal("but not two")
	}

	with(ana, map[string]int{ModWildGarden: 1, ModYield: 100, ModSeedBack: 100})
	ana.Bag = map[string]int{}
	d.harvest(ana, plot(0, "navet", 9))
	if ana.Bag["navet"] != d.content.Crops["navet"].Amount || ana.Bag["graine-navet"] != 0 {
		t.Fatalf("Jardin sauvage, plain crop: %v", ana.Bag)
	}
	d.harvest(ana, plot(0, "navet-lune", 9))
	if ana.Bag["navet-lune"] != 2*d.content.Crops["navet-lune"].Amount+1 {
		t.Fatalf("Jardin sauvage, wild crop: %v", ana.Bag)
	}
}

func TestKitchenTalents(t *testing.T) {
	d := joined(t, testMap(t, ".@.."), "ana")
	ana := d.Player("ana")
	b := &Building{Kind: BuildingPot, At: Point{2, 0}, W: 1, H: 1, Owner: "ana"}
	d.addBuilding(b)
	ana.Facing = protocol.Right
	ana.Bag = map[string]int{"ble": 3}
	with(ana, map[string]int{ModSaveFood: 100, ModDoubleDish: 100})
	if r := d.Cook("ana", "galette-de-ble", t0.Add(time.Second)); !r.OK || ana.Bag["galette-de-ble"] != 2 || ana.Bag["ble"] != 3 {
		t.Fatalf("cook: %+v %v", r, ana.Bag)
	}
	with(ana, map[string]int{ModFeast: 1, ModMealHP: 3})
	d.eatDish(ana, "galette-de-ble")
	if got, want := ana.mealMods[ModSaveEnergy], 2*d.content.Cooking["galette-de-ble"].Bonus[ModSaveEnergy]; got != want {
		t.Fatalf("Grand festin: bonus %d, want %d", got, want)
	}
	ana.HP, ana.Bag["ration"] = 2, 1
	d.eatFood(ana, "ration")
	if ana.HP != 3 {
		t.Fatalf("Grand festin: a ration heals 1, health %d", ana.HP)
	}
}

func TestForestPact(t *testing.T) {
	d := joined(t, testMap(t, ".@.."), "ana")
	ana := d.Player("ana")
	with(ana, map[string]int{ModForestPact: 1})
	ana.Bag = map[string]int{}
	bush := d.newNode(FirstWildID, "buisson-baies", Point{2, 0}, d.content.Nature["buisson-baies"].Mature())
	d.addNode(bush)
	d.pick(ana, bush)
	if ana.Bag["baies"] != 2*d.content.Nature["buisson-baies"].Amount {
		t.Fatalf("berries %d", ana.Bag["baies"])
	}
	if wait, want := bush.GrowAt-d.minutes, d.content.Nature["buisson-baies"].Regrow*30; wait != want {
		t.Fatalf("grows back in %.0f min, want %.0f", wait, want)
	}
	tree := d.newNode(FirstWildID+1, "arbre", Point{3, 0}, d.content.Nature["arbre"].Mature())
	d.addNode(tree)
	tree.Hits = 1
	d.strike(ana, tree, t0)
	if ana.Bag["bois"] != d.content.Nature["arbre"].Amount-1 {
		t.Fatalf("wood %d", ana.Bag["bois"])
	}
}

func TestStealthAndMistChild(t *testing.T) {
	d := joined(t, testMap(t, ".@........"), "ana")
	ana := d.Player("ana")
	c, _ := d.spawn("ronceau", Point{5, 0}, false) // 4 tiles away
	if !d.sees(c, ana, 4) {
		t.Fatal("in plain sight")
	}
	with(ana, map[string]int{ModStealth: 1})
	if d.sees(c, ana, 4) {
		t.Fatal("Pas feutré: 3 tiles only")
	}
	with(ana, map[string]int{ModMistChild: 1})
	if !d.sees(c, ana, 2) {
		t.Fatal("out of the mist, seen 2 tiles farther")
	}
	d.Map.mist = make([]bool, d.Map.Width*d.Map.Height)
	d.Map.mist[ana.Pos.X] = true
	if d.sees(c, ana, 9) {
		t.Fatal("in the mist, unseen")
	}
	c.Pos = Point{2, 0}
	if !d.sees(c, ana, 9) {
		t.Fatal("unless it touches them")
	}
}

func TestBoundSouls(t *testing.T) {
	d := joined(t, testMap(t, ".@........"), "ana")
	ana := d.Player("ana")
	pet := tameAt(t, d, "chevre-lichen", Point{4, 0}, ana)
	hp := d.creatureMaxHP(pet)
	with(ana, map[string]int{ModBoundSouls: 1})
	if d.creatureMaxHP(pet) != 2*hp {
		t.Fatalf("health %d, want %d", d.creatureMaxHP(pet), 2*hp)
	}
	pen := &Building{Kind: d.cdef(pet).Taming.Habitat, At: Point{6, 0}, W: 1, H: 1, Owner: "ana"}
	d.addBuilding(pen)
	pet.Home, pet.Mode, pet.Fed = pen.ID, protocol.ModeHome, true
	d.petsMorning()
	if pen.Ready != 0 {
		t.Fatalf("installed creatures give nothing: %d", pen.Ready)
	}
	with(ana, map[string]int{ModProduction: 300, ModStock: 1})
	pet.Fed = true
	d.petsMorning()
	if want := d.cdef(pet).Taming.StockMax + 1; pen.Ready != want {
		t.Fatalf("stock %d, want %d", pen.Ready, want)
	}
}

func TestOpenHand(t *testing.T) {
	d := joined(t, testMap(t, ".@.."), "ana")
	ana := d.Player("ana")
	v := &Villager{ID: "bram", Pos: Point{2, 0}, Bonds: map[string]*Bond{}}
	d.villagers["bram"] = v
	r := d.content.Romance
	with(ana, map[string]int{ModChat: 5, ModFriendship: 20})
	d.talk(ana, v)
	if got, want := v.Bonds["ana"].Points, (r.Talk+5)*120/100; got != want {
		t.Fatalf("chat %d, want %d", got, want)
	}
	v.Bonds["ana"] = &Bond{}
	with(ana, map[string]int{ModOpenHand: 1, ModKeepGift: 100})
	ana.Bag = map[string]int{"pierre": 1}
	d.talk(ana, v)
	d.gift(ana, v, "pierre")
	if got := v.Bonds["ana"].Points; got != 2*r.Gift[protocol.MoodLike] || ana.Bag["pierre"] != 1 {
		t.Fatalf("gift %d points, bag %v", got, ana.Bag)
	}
}

func TestMendAndRations(t *testing.T) {
	d := joined(t, testMap(t, ".@........"), "ana")
	ana := d.Player("ana")
	fence := &Building{Kind: BuildingFence, At: Point{5, 0}, W: 1, H: 1, HP: 1, Owner: "ana"}
	rack := &Building{Kind: BuildingRack, At: Point{7, 0}, W: 2, H: 1, Load: 3, Owner: "ana"}
	d.addBuilding(fence)
	d.addBuilding(rack)
	with(ana, map[string]int{ModMend: 2, ModDoubleRation: 100})
	d.mendFences()
	d.dryRacks()
	if fence.HP != 3 || rack.Ready != 6 {
		t.Fatalf("fence %d, rations %d", fence.HP, rack.Ready)
	}
}
