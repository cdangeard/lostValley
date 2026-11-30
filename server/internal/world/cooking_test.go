package world

import (
	"os"
	"strings"
	"testing"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

func TestFruitBearsAgainAfterPicking(t *testing.T) {
	d, p := farmer(t, "@..")
	field := Point{1, 0}
	p.Bag["graine-tomate"] = 1
	mustUse(t, d, "houe", t0)
	mustUse(t, d, "graine-tomate", t0)
	def := d.content.Crops["tomate"]
	if def.Regrow <= 0 {
		t.Fatal("tomatoes should bear again")
	}
	grow := func(days int) {
		for i := 0; i < days; i++ {
			d.plots[field].Watered = true
			d.growPlots()
		}
	}
	grow(def.Days)
	mustUse(t, d, "", t0)
	if p.Bag["tomate"] < def.Amount {
		t.Fatalf("picked: %v", p.Bag)
	}
	pl := d.plots[field]
	if pl.State != protocol.PlotCrop || pl.Crop != "tomate" || d.ripe(pl) {
		t.Fatalf("the plant should stay, unripe: %+v", pl)
	}
	grow(def.Regrow - 1)
	if d.ripe(pl) {
		t.Fatal("ripe again too soon")
	}
	grow(1)
	if !d.ripe(pl) {
		t.Fatalf("ripe again after %d days: %+v", def.Regrow, pl)
	}
}

func TestEveryNewCropGivesItsProduce(t *testing.T) {
	c := testContent(t)
	for _, crop := range []string{"carotte", "pomme-de-terre", "tomate", "fraise", "citrouille"} {
		def, ok := c.Crops[crop]
		if !ok || def.Harvest != crop || c.Items[crop] == "" || c.Food[crop] <= 0 {
			t.Errorf("crop %q: %+v", crop, def)
		}
	}
}

// potDomain puts ana in front of a pot.
func potDomain(t *testing.T) (*Domain, *Player, *steps) {
	t.Helper()
	d, p := farmer(t, "@..")
	habitat(d, BuildingPot, Point{1, 0})
	return d, p, &steps{t0}
}

func TestCookAtThePot(t *testing.T) {
	d, p, s := potDomain(t)
	if r := d.Use("ana", "", s.next()); !r.OK || !hasNotice(r.Events, protocol.NoticeCooking) {
		t.Fatalf("facing the pot opens the recipes: %+v", r)
	}
	if r := d.Cook("ana", "ragout-de-feves", s.next()); r.Reason != ReasonNoItem {
		t.Fatalf("without ingredients: %+v", r)
	}
	if r := d.Cook("ana", "gateau-mystere", s.next()); r.Reason != ReasonBadKind {
		t.Fatalf("unknown dish: %+v", r)
	}
	p.Bag["feve"], p.Bag["pomme-de-terre"], p.Bag["carotte"] = 4, 1, 1
	xp := p.XP
	r := d.Cook("ana", "ragout-de-feves", s.next())
	if !r.OK || !hasNotice(r.Events, protocol.NoticeCooked) {
		t.Fatalf("cook: %+v", r)
	}
	if p.Bag["ragout-de-feves"] != 1 || p.Bag["feve"] != 1 || p.Bag["carotte"] != 0 || p.XP <= xp {
		t.Fatalf("after cooking: bag %v xp %d", p.Bag, p.XP)
	}
	if _, left := p.Bag["carotte"]; left {
		t.Fatal("used-up ingredients leave the bag")
	}
	p.Facing = protocol.Down
	p.Bag["feve"], p.Bag["pomme-de-terre"], p.Bag["carotte"] = 3, 1, 1
	if r := d.Cook("ana", "ragout-de-feves", s.next()); r.Reason != ReasonNothing {
		t.Fatalf("away from the pot: %+v", r)
	}
}

func TestDishBonusLastsUntilMorning(t *testing.T) {
	d, p, s := potDomain(t)
	p.Facing = protocol.Down // not at the pot: dishes are eaten anywhere
	p.Bag["ragout-de-feves"], p.Bag["soupe-de-navet"] = 2, 1
	p.Energy, p.HP = 10, 3

	r := d.Use("ana", "ragout-de-feves", s.next())
	if !r.OK || !hasNotice(r.Events, protocol.NoticeAte) {
		t.Fatalf("eat: %+v", r)
	}
	ragout := d.content.Cooking["ragout-de-feves"]
	if p.Energy != 10+ragout.Energy || p.HP != 3+ragout.HP || p.Meal != "ragout-de-feves" {
		t.Fatalf("after the stew: energy %d hp %d meal %q", p.Energy, p.HP, p.Meal)
	}
	if p.mod("degatsHache") != p.mods["degatsHache"]+1 || d.stats(p).Meal != "ragout-de-feves" {
		t.Fatalf("stew bonus: %d", p.mod("degatsHache"))
	}

	// A second dish replaces the first one's bonus.
	if r := d.Use("ana", "soupe-de-navet", s.next()); !r.OK {
		t.Fatalf("soup: %+v", r)
	}
	if p.mod("degatsHache") != p.mods["degatsHache"] || d.maxHP(p) != d.content.Health.Max+2 {
		t.Fatalf("soup bonus: hache %d maxHP %d", p.mod("degatsHache"), d.maxHP(p))
	}

	// Full and already fed the same way: nothing to gain.
	p.Bag["soupe-de-navet"] = 1
	p.HP, p.Energy = d.maxHP(p), d.maxEnergy(p)
	if r := d.Use("ana", "soupe-de-navet", s.next()); r.Reason != ReasonFullHealth {
		t.Fatalf("eating for nothing: %+v", r)
	}

	// It survives a save, and wears off in the morning.
	snap, _ := d.Snapshot(s.next())
	d2 := NewDomain(d.Map, d.content, 2)
	d2.Restore(snap)
	if q := d2.Player("ana"); q.Meal != "soupe-de-navet" || d2.maxHP(q) != d.maxHP(p) {
		t.Fatalf("restored meal: %+v", q)
	}
	d.minutes += 60
	d.sleepThrough(s.next())
	if p.Meal != "" || d.maxHP(p) != d.content.Health.Max || p.HP != d.maxHP(p) {
		t.Fatalf("morning: meal %q maxHP %d hp %d", p.Meal, d.maxHP(p), p.HP)
	}
}

func TestCookingContentIsChecked(t *testing.T) {
	raw := strings.Replace(testContentJSON(t), `"ingredients": { "ble": 3 }`, `"ingredients": { "ble": 3, "licorne": 1 }`, 1)
	if _, err := ParseContent([]byte(raw)); err == nil || !strings.Contains(err.Error(), "licorne") {
		t.Fatalf("unknown ingredient: %v", err)
	}
	raw = strings.Replace(testContentJSON(t), `"bonus": { "esquive": 20 }`, `"bonus": { "voler": 20 }`, 1)
	if _, err := ParseContent([]byte(raw)); err == nil || !strings.Contains(err.Error(), "voler") {
		t.Fatalf("unknown bonus: %v", err)
	}
}

func testContentJSON(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../../assets/data/contenu.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
