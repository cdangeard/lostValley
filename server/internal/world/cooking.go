package world

import (
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// Cooking. A pot built in the domain turns produce into dishes (recipes in
// contenu.json "cuisine"). Eating a dish heals, gives energy back and grants
// its bonus until the next morning; a second dish replaces the first one's
// bonus.

// isDish reports whether item is cooked at the pot.
func (d *Domain) isDish(item string) bool {
	_, ok := d.content.Cooking[item]
	return ok
}

// setMeal makes dish the one whose bonus p enjoys ("" for none).
func (d *Domain) setMeal(p *Player, dish string) {
	def, ok := d.content.Cooking[dish]
	if !ok {
		p.Meal, p.mealMods = "", nil
		return
	}
	p.Meal = dish
	p.mealMods = map[string]int{}
	for k, v := range def.Bonus {
		if p.mods[ModFeast] > 0 {
			v *= 2
		}
		p.mealMods[k] = v
	}
}

// Cook makes one dish at the pot the player faces, from the ingredients in
// their bag.
func (d *Domain) Cook(id, dish string, now time.Time) Result {
	p := d.players[id]
	if res, ok := d.ready(p, now); !ok {
		return res
	}
	def, ok := d.content.Cooking[dish]
	if !ok {
		return Result{Reason: ReasonBadKind}
	}
	if b := d.bAt[p.Pos.Step(p.Facing)]; b == nil || b.Kind != BuildingPot {
		return Result{Reason: ReasonNothing}
	}
	for in, n := range def.Ingredients {
		if p.Bag[in] < n {
			return Result{Reason: ReasonNoItem}
		}
	}
	if !d.chance(p.mod(ModSaveFood)) {
		for in, n := range def.Ingredients {
			if p.Bag[in] -= n; p.Bag[in] <= 0 {
				delete(p.Bag, in)
			}
		}
	}
	p.Bag[dish] += 1 + d.extra(p.mod(ModDoubleDish))
	events := []Event{d.bagEvent(p), notice(p.ID, protocol.NoticeCooked, dish)}
	events = append(events, d.gainXP(p, XPCook)...)
	return d.afterAction(p, d.content.Combat.MoveTicks, now, UseCooldown, events)
}

// eatDish eats a dish from the bag. It is refused only when it would do
// nothing at all: full health and energy, and the same bonus already on.
func (d *Domain) eatDish(p *Player, dish string) ([]Event, string) {
	def := d.content.Cooking[dish]
	if p.Bag[dish] <= 0 {
		return nil, ReasonNoItem
	}
	if p.Meal == dish && p.HP >= d.maxHP(p) && p.Energy >= d.maxEnergy(p) {
		return nil, ReasonFullHealth
	}
	if p.Bag[dish]--; p.Bag[dish] <= 0 {
		delete(p.Bag, dish)
	}
	d.setMeal(p, dish)
	p.HP = min(d.maxHP(p), p.HP+def.HP+p.mod(ModMealHP))
	p.Energy = min(d.maxEnergy(p), p.Energy+def.Energy+p.mod(ModMealEnergy))
	d.clampStats(p) // the previous dish's bonus may have raised a maximum
	return []Event{d.bagEvent(p), d.statsEvent(p), d.playerEvent(p), notice(p.ID, protocol.NoticeAte, dish)}, ""
}
